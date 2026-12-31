package dashboard

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

type view struct {
	options
	rows       []row
	shown      []row
	stats      string
	placement  string
	issues     string
	updated    time.Time
	failure    string
	coreLine   string
	loading    bool
	offset     int
	selected   int
	container  int
	logs       logFrame
	paused     bool
	namespaces []string
	picker     *namespacePicker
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
	v.placement, v.issues = podDetails(rows)
	v.rebuild()
}

// Derive placement and error counts from the existing pod list. No extra
// node or event permissions are required to render this part of the summary.
func podDetails(rows []row) (string, string) {
	nodes := make(map[string]bool)
	reasons := make(map[string]int)
	unscheduled := 0
	for _, r := range rows {
		if r.node == "" {
			unscheduled++
		} else {
			nodes[r.node] = true
		}
		if !r.healthy && !r.done {
			reasons[r.state]++
		}
	}
	placement := fmt.Sprintf("%d assigned   %d unscheduled   %s", len(rows)-unscheduled, unscheduled, countLabel(len(nodes), "distinct node"))
	if len(reasons) == 0 {
		return placement, "None"
	}
	parts := make([]string, 0, len(reasons))
	for reason, count := range reasons {
		parts = append(parts, fmt.Sprintf("%d %s", count, plain(reason)))
	}
	sort.Strings(parts)
	return placement, strings.Join(parts, "   ")
}

// Keep the selection on the same namespaced pod when a rollout changes
// the order. Only rebuild the filtered list on a poll or a filter change.
func (v *view) rebuild() {
	previous := v.current()
	v.stats, v.shown = v.summary()
	for i, r := range v.shown {
		if r.namespace == previous.namespace && r.name == previous.name {
			v.selected = i
			if r.uid != previous.uid || v.container >= len(r.containers) {
				v.container = 0
			}
			return
		}
	}
	v.selected = max(0, min(v.selected, len(v.shown)-1))
	v.container = 0
}

func countLabel(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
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
	return fmt.Sprintf("%s   %d ready   %d completed   %d need attention   %s",
		countLabel(len(v.rows), "pod"), ready, done, len(v.rows)-ready-done, countLabel(restarts, "restart")), shown
}

func (v view) scope() string {
	ns := v.namespace
	if v.all {
		ns = "all"
	}
	s := "Context: " + v.cluster + "   Namespace: " + ns
	if !v.once {
		if v.all {
			ns = "* (all)"
		}
		s = "[SCOPE]  Namespace: " + ns + "   Context: " + v.cluster
	}
	if v.search != "" {
		s += "   Name: " + v.search
	}
	if v.problems {
		s += "   Problems only"
	}
	return plain(s)
}

func (v view) heading() string {
	title := "KUBEM8  /  POD DASHBOARD"
	if v.demo {
		title += "  [DEMO]"
	}
	return title
}

func (v view) title() string {
	title := v.heading()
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
	if width == 0 {
		for _, r := range v.rows {
			c.name = max(c.name, len(v.name(r)))
			c.state = max(c.state, len(r.state))
		}
	} else {
		c.state = min(20, max(12, width/4))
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
	c := v.columns(0)
	fmt.Fprintln(w, v.title())
	fmt.Fprintln(w, v.scope())
	fmt.Fprintln(w, v.stats)
	if v.coreLine != "" {
		fmt.Fprintln(w, v.coreLine)
	}
	fmt.Fprintln(w, c.header(v.all))
	for _, r := range v.shown {
		fmt.Fprintln(w, v.line(c, r))
	}
	if len(v.shown) == 0 {
		fmt.Fprintln(w, v.empty())
	}
}

// Fill the remaining width of a bar and put its shortcuts at the right edge.
func bar(width int, label, keys string) string {
	gap := width - runewidth.StringWidth(label) - runewidth.StringWidth(keys)
	if gap < 2 {
		gap += runewidth.StringWidth(keys)
		keys = ""
	}
	return label + strings.Repeat(" ", max(0, gap)) + keys
}

func (v *view) logHeader(width int) string {
	if len(v.shown) == 0 {
		return bar(width, " LOGS   No pod selected", "L hide ")
	}
	status, keys := "LIVE", "Space pause "
	switch {
	case v.paused:
		status, keys = "PAUSED", "Space resume "
	case v.logs.failure != "":
		status, keys = "UNAVAILABLE", "R retry "
	case v.logs.finished:
		status, keys = "ENDED", "R reconnect "
	}
	r := v.current()
	container := ""
	if n := len(r.containers); n > 0 {
		container = " / " + r.containers[v.container]
		if n > 1 {
			container += fmt.Sprintf(" (%d/%d)", v.container+1, n)
			keys = "C container   " + keys
		}
	}
	prefix := " LOGS   " + status + "   "
	name := r.namespace + "/" + r.name
	if len(prefix)+len(name)+len(container)+len(keys)+2 > width {
		prefix = " LOGS " + status + "  "
		keys = strings.Replace(keys, "C container   ", "C next  ", 1)
	}
	return bar(width, prefix+fit(name, max(10, width-len(prefix)-len(container)-1))+container, keys)
}

// Work backward from the newest record so wrapped lines never spill into
// the pod table. Only wrap records that can be visible in the current frame.
func (v *view) logRows(width, height int) []string {
	lines := v.logs.lines
	if v.logs.failure != "" {
		lines = append(lines, "Error: "+v.logs.failure)
	} else if len(lines) == 0 && len(v.shown) > 0 {
		if v.logs.finished {
			return []string{"No logs returned."}
		}
		return []string{"Waiting for logs..."}
	}
	rows := make([]string, height)
	for i := len(lines) - 1; i >= 0 && height > 0; i-- {
		line := lines[i]
		if len(line) <= width {
			height--
			rows[height] = line
			continue
		}
		parts := strings.Split(runewidth.Wrap(line, width), "\n")
		n := min(height, len(parts))
		height -= n
		copy(rows[height:], parts[len(parts)-n:])
	}
	return rows[height:]
}

func (v *view) draw(screen tcell.Screen) {
	width, height := screen.Size()
	base := tcell.StyleDefault
	accent, good, bad, muted, critical := base, base, base, base, base
	header, selected := base.Reverse(true), base.Reverse(true).Bold(true)
	if !v.noColor {
		accent = base.Foreground(tcell.ColorAqua)
		good = base.Foreground(tcell.ColorLightGreen)
		bad = base.Foreground(tcell.ColorOrange)
		muted = base.Foreground(tcell.ColorLightSkyBlue)
		critical = base.Foreground(tcell.ColorLightCoral)
		header = base.Foreground(tcell.ColorLightCyan).Background(tcell.NewHexColor(0x21405a)).Bold(true)
		selected = base.Foreground(tcell.ColorBlack).Background(tcell.NewHexColor(0x69ded0))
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
	panes := v.layout(height)
	rate := fmt.Sprintf("Refresh %ds  [-/+] ", v.interval)
	y := 0
	if panes.framed {
		border := "+" + strings.Repeat("-", width-2) + "+"
		title := v.heading()
		if !panes.detailed {
			title = v.title()
		}
		put(0, border, muted)
		if width < 60 {
			title = "KUBEM8"
			if v.demo {
				title += "  [DEMO]"
			}
		}
		put(1, "|"+bar(width-2, " "+runewidth.Truncate(title, width-6-len(rate), "..."), rate)+"|", accent.Bold(true))
		put(2, border, muted)
		y = 3
	} else {
		put(0, bar(width, " "+v.title(), rate), accent.Bold(true))
		y = 1
	}
	status := func(label, value string, style tcell.Style) {
		put(y, "              "+plain(value), base)
		put(y, " ["+label+"]", style.Bold(true))
		y++
	}
	if panes.detailed {
		stamp := "Waiting for pod data..."
		if !v.updated.IsZero() {
			stamp = v.updated.Format("Mon Jan 02 15:04:05 MST")
			if v.loading {
				stamp += "   refreshing"
			}
		}
		put(y, " "+stamp, base)
		y++
		status("CONTEXT", v.cluster, muted)
		scope := v.namespace
		if v.all {
			scope = "* (all)"
		}
		if v.search != "" {
			scope += "   Name: " + v.search
		}
		if v.problems {
			scope += "   Problems only"
		}
		status("NAMESPACE", scope, muted)
		status("PODS", v.stats, muted)
		status("PLACEMENT", v.placement, muted)
		issueStyle := bad
		if v.issues == "None" {
			issueStyle = good
		}
		status("ISSUES", v.issues, issueStyle)
	} else {
		put(y, " "+v.scope(), base)
		put(y+1, " [PODS]   "+v.stats, muted)
		y += 2
	}
	if v.failure != "" {
		prefix := "Error: "
		if !v.updated.IsZero() {
			prefix = "STALE: "
		}
		put(y, " "+prefix+plain(v.failure), bad.Bold(true))
	} else if v.coreLine != "" {
		status("CORE", strings.TrimPrefix(v.coreLine, "Core: "), muted)
	}
	first, capacity := panes.firstPod, panes.capacity
	if panes.logLines > 0 {
		put(panes.logHeader, v.logHeader(width), header)
		for i, line := range v.logRows(width-1, panes.logLines) {
			style := base
			switch {
			case strings.Contains(line, "ERROR"), strings.Contains(line, "FATAL"), strings.HasPrefix(line, "Error:"):
				style = critical
			case strings.Contains(line, "WARN"):
				style = bad
			}
			put(panes.logHeader+1+i, " "+line, style)
		}
	}

	c := v.columns(width - 2)
	put(first-1, bar(width, "  "+c.header(v.all), ""), header)
	v.keepVisible(capacity)
	end := min(len(v.shown), v.offset+capacity)
	if len(v.shown) == 0 {
		put(first, "  "+v.empty(), muted)
	}
	for i := v.offset; i < end; i++ {
		r := v.shown[i]
		style := bad
		if r.healthy {
			style = good
		} else if r.done {
			style = muted
		}
		line := v.line(c, r)
		if i == v.selected {
			put(first+i-v.offset, bar(width, "> "+line, ""), selected)
		} else {
			put(first+i-v.offset, "  "+line, style)
		}
	}
	move := "select"
	if v.pages {
		move = "page"
	}
	if v.picker != nil {
		label, input, help := v.namespacePrompt(width)
		put(height-3, bar(width, label, ""), header)
		put(height-2, bar(width, input, ""), selected)
		put(height-1, bar(width, help, ""), accent)
		return
	}
	keys := " Up/Down " + move + "   N namespace   U problems   L logs   R refresh   P mode   [ ] page   Q quit"
	if width < 101 {
		keys = " Up/Down " + move + "  N namespace  U filter  L logs  R refresh  P mode  Q quit"
	}
	if width < 76 {
		keys = " N namespace  U filter  L logs  Q quit"
	}
	if height < 15 && !v.noLogs {
		keys = " N namespace  Q quit  Logs need 15 rows"
	}
	position := ""
	if len(v.shown) > 0 {
		position = fmt.Sprintf("%d/%d ", v.selected+1, len(v.shown))
	}
	put(height-1, bar(width, keys, position), accent)
}
