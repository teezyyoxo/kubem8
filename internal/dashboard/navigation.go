package dashboard

import (
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// The first four lines are the dashboard summary. Reserve a header for each
// visible pane and one line for controls. Compact terminals keep the table.
func (v *view) layout(height int) (firstPod, capacity int) {
	firstPod = 5
	if !v.noLogs && height >= 15 {
		available := height - 7
		// Give spare space back to the log pane for short, filtered lists.
		firstPod += 1 + min(logTail, max(available*2/5, available-max(4, len(v.shown))))
	}
	return firstPod, max(1, height-firstPod-1)
}

func (v *view) current() row {
	if len(v.shown) == 0 {
		return row{}
	}
	return v.shown[v.selected]
}

func (v *view) target(width, height int) logTarget {
	first, _ := v.layout(height)
	if width < 42 || first == 5 || len(v.shown) == 0 {
		return logTarget{}
	}
	r := v.current()
	t := logTarget{namespace: r.namespace, name: r.name, uid: r.uid, state: r.state, restarts: r.restarts}
	if len(r.containers) > 0 {
		t.container = r.containers[v.container]
	}
	return t
}

func (v *view) keepVisible(size int) {
	if v.pages {
		v.offset = v.selected / size * size
		return
	}
	v.offset = min(v.offset, max(0, len(v.shown)-size), v.selected)
	v.offset = max(v.offset, v.selected-size+1)
}

func (v *view) navigate(event tcell.Event, height int) (quit, refresh bool) {
	if v.picker != nil {
		if key, ok := event.(*tcell.EventKey); ok {
			return v.namespaceKey(key)
		}
		return false, false
	}
	first, size := v.layout(height)
	step := 1
	if v.pages {
		step = size
	}
	next := v.selected
	switch e := event.(type) {
	case *tcell.EventMouse:
		switch e.Buttons() {
		case tcell.WheelUp:
			next -= step
		case tcell.WheelDown:
			next += step
		case tcell.Button1:
			_, y := e.Position()
			index := v.offset + y - first
			if y >= first && y < first+size && index < len(v.shown) {
				next = index
			}
		}
	case *tcell.EventKey:
		switch e.Key() {
		case tcell.KeyCtrlC, tcell.KeyEscape:
			return true, false
		case tcell.KeyUp:
			next -= step
		case tcell.KeyDown:
			next += step
		case tcell.KeyPgUp:
			next -= size
		case tcell.KeyPgDn:
			next += size
		case tcell.KeyHome:
			next = 0
		case tcell.KeyEnd:
			next = len(v.shown) - 1
		case tcell.KeyRune:
			switch unicode.ToLower(e.Rune()) {
			case 'q':
				return true, false
			case 'r':
				return false, true
			case 'n':
				v.openNamespaces()
			case 'k':
				next -= step
			case 'j':
				next += step
			case '[':
				next -= size
			case ']':
				next += size
			case 'p':
				v.pages = !v.pages
			case 'u':
				v.problems = !v.problems
				v.offset = 0
				if r := v.current(); v.problems && (r.done || r.healthy) {
					v.selected, v.container = 0, 0
				}
				v.rebuild()
				return false, false
			case 'l':
				v.noLogs = !v.noLogs
			case 'c':
				if n := len(v.current().containers); first > 5 && n > 1 {
					v.container = (v.container + 1) % n
				}
			case ' ':
				if first > 5 && len(v.shown) > 0 && !v.logs.finished {
					v.paused = !v.paused
				}
			}
		}
	}
	next = max(0, min(next, len(v.shown)-1))
	if next != v.selected {
		v.selected, v.container = next, 0
	}
	return false, false
}
