package dashboard

import (
	"fmt"
	"io"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

type view struct {
	options
	rows     []row
	updated  time.Time
	failure  string
	coreLine string
	loading  bool
	offset   int
}

func (v *view) accept(rows []row, err error) {
	v.loading = false
	if err != nil {
		v.failure = err.Error()
		return // Keep the previous snapshot and mark it stale.
	}
	v.failure = ""
	v.updated = time.Now()
	v.rows = rows
}

func (v view) summary() (string, []row) {
	ready, done, restarts := 0, 0, 0
	shown := make([]row, 0, len(v.rows))
	for _, r := range v.rows {
		restarts += r.restarts
		if r.healthy {
			ready++
		} else if r.done {
			done++
		}
		if !v.problems || (!r.done && !r.healthy) {
			shown = append(shown, r)
		}
	}
	return fmt.Sprintf("%d pods   %d ready   %d completed   %d need attention   %d restarts",
		len(v.rows), ready, done, len(v.rows)-ready-done, restarts), shown
}

func (v view) scope() string {
	ns := v.namespace
	if v.all {
		ns = "all"
	}
	s := "Context: " + v.cluster + "   Namespace: " + ns
	if v.search != "" {
		s += "   Name: " + v.search
	}
	if v.problems {
		s += "   Problems only"
	}
	return plain(s)
}

func (v view) title() string {
	title := "KUBEM8  /  POD DASHBOARD"
	if v.demo {
		title += "  [DEMO]"
	}
	if !v.updated.IsZero() {
		title += "    " + v.updated.Format("15:04:05 MST")
	}
	if v.loading {
		title += "    refreshing"
	}
	return title
}

func (v view) empty() string {
	if v.updated.IsZero() {
		return "Waiting for pod data..."
	}
	if v.problems && len(v.rows) > 0 {
		return "No pods need attention."
	}
	return "No matching pods."
}

type columns struct {
	name, state int
	node        bool
}

func (v view) name(r row) string {
	if v.all {
		return r.namespace + "/" + r.name
	}
	return r.name
}

func (v view) columns(width int) columns {
	c := columns{name: 24, state: 16, node: width == 0 || width >= 100}
	for _, r := range v.rows {
		c.name = max(c.name, len(v.name(r)))
		c.state = max(c.state, len(r.state))
	}
	if width != 0 {
		c.state = min(c.state, max(12, width/4))
		budget := width - 22 - c.state
		if c.node {
			budget -= 18
		}
		c.name = max(6, budget)
	}
	return c
}

// Retain the suffix that distinguishes replicas when names are too wide.
func fit(s string, width int) string {
	if len(s) <= width {
		return s
	}
	left := (width - 3) / 2
	return s[:left] + "..." + s[len(s)-(width-left-3):]
}

func (c columns) line(name, ready, state, restarts, node string) string {
	text := fmt.Sprintf("%-*s  %7s  %-*s  %8s", c.name, fit(name, c.name), ready, c.state, fit(state, c.state), restarts)
	if c.node {
		text += "  " + node
	}
	return plain(text)
}

func (c columns) header(all bool) string {
	title := "POD"
	if all {
		title = "NAMESPACE/POD"
	}
	return c.line(title, "READY", "STATE", "RESTARTS", "NODE")
}

func (v view) line(c columns, r row) string {
	return c.line(v.name(r), fmt.Sprintf("%d/%d", r.ready, r.total), r.state, fmt.Sprint(r.restarts), firstNode(r.node))
}

func firstNode(node string) string {
	if node == "" {
		return "-"
	}
	return node
}

func (v view) snapshot(w io.Writer) {
	summary, rows := v.summary()
	c := v.columns(0)
	fmt.Fprintln(w, v.title())
	fmt.Fprintln(w, v.scope())
	fmt.Fprintln(w, summary)
	if v.coreLine != "" {
		fmt.Fprintln(w, v.coreLine)
	}
	fmt.Fprintln(w, c.header(v.all))
	for _, r := range rows {
		fmt.Fprintln(w, v.line(c, r))
	}
	if len(rows) == 0 {
		fmt.Fprintln(w, v.empty())
	}
}

func (v *view) draw(screen tcell.Screen) {
	width, height := screen.Size()
	base := tcell.StyleDefault
	accent, good, bad, muted := base, base, base, base
	if !v.noColor {
		accent = base.Foreground(tcell.ColorAqua)
		good = base.Foreground(tcell.ColorLightGreen)
		bad = base.Foreground(tcell.ColorOrange)
		muted = base.Foreground(tcell.ColorLightSkyBlue)
	}
	put := func(y int, s string, style tcell.Style) {
		x := 0
		for _, r := range s {
			w := runewidth.RuneWidth(r)
			if x+w > width {
				break
			}
			if w < 1 {
				continue
			}
			screen.SetContent(x, y, r, nil, style)
			x += w
		}
	}
	screen.Clear()
	defer screen.Show()
	if height < 7 || width < 42 {
		put(0, "Enlarge window (42x7) or Q to quit", bad)
		return
	}
	put(0, v.title(), accent.Bold(true))
	put(1, v.scope(), base)
	summary, rows := v.summary()
	if !v.updated.IsZero() {
		put(2, summary, muted)
	}
	if v.failure != "" {
		prefix := "Error: "
		if !v.updated.IsZero() {
			prefix = "STALE: "
		}
		put(3, prefix+plain(v.failure), bad.Bold(true))
	} else if v.coreLine != "" {
		put(3, v.coreLine, muted)
	}
	c := v.columns(width)
	put(4, c.header(v.all), base.Bold(true))
	capacity := height - 6
	v.offset = min(v.offset, v.lastOffset(len(rows), capacity))
	end := min(len(rows), v.offset+capacity)
	if len(rows) == 0 {
		put(5, v.empty(), muted)
	}
	for i := v.offset; i < end; i++ {
		r := rows[i]
		style := bad
		if r.healthy {
			style = good
		} else if r.done {
			style = muted
		}
		put(i-v.offset+5, v.line(c, r), style)
	}
	mode := "scroll"
	if v.pages {
		mode = "pages"
	}
	keys := "Q quit  R refresh  P " + mode + "  U problems  [ ] page"
	if width < 76 {
		keys = "Q quit  R refresh  P mode  U filter"
	}
	if len(rows) > 0 {
		keys += fmt.Sprintf("  %d-%d/%d", v.offset+1, end, len(rows))
	}
	put(height-1, fmt.Sprintf("%s  %ds", keys, v.interval), accent)
}

func (v view) lastOffset(count, size int) int {
	if v.pages && count > 0 {
		return ((count - 1) / size) * size
	}
	return max(0, count-size)
}

func (v *view) navigate(event tcell.Event, height int) (quit, refresh bool) {
	size := max(1, height-6)
	step := 1
	if v.pages {
		step = size
	}
	delta := 0
	switch e := event.(type) {
	case *tcell.EventResize:
		if v.pages {
			v.offset = v.offset / size * size
		}
	case *tcell.EventMouse:
		switch e.Buttons() {
		case tcell.WheelUp:
			delta = -step
		case tcell.WheelDown:
			delta = step
		}
	case *tcell.EventKey:
		switch e.Key() {
		case tcell.KeyCtrlC, tcell.KeyEscape:
			return true, false
		case tcell.KeyUp:
			delta = -step
		case tcell.KeyDown:
			delta = step
		case tcell.KeyPgUp:
			delta = -size
		case tcell.KeyPgDn:
			delta = size
		case tcell.KeyHome:
			v.offset = 0
		case tcell.KeyEnd:
			_, rows := v.summary()
			v.offset = v.lastOffset(len(rows), size)
		case tcell.KeyRune:
			switch unicode.ToLower(e.Rune()) {
			case 'q':
				return true, false
			case 'r':
				return false, true
			case '[':
				delta = -size
			case ']':
				delta = size
			case 'p':
				v.pages = !v.pages
				v.offset = v.offset / size * size
			case 'u':
				v.problems = !v.problems
				v.offset = 0
			}
		}
	}
	v.offset = max(0, v.offset+delta)
	return false, false
}
