package dashboard

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

type namespacePicker struct {
	input       []rune
	index       int
	invalid     bool
	loading     bool
	unavailable bool
}

var namespaceName = regexp.MustCompile("^[a-z0-9]([-a-z0-9]*[a-z0-9])?$")

// Each opening owns a single result channel. Closing the picker discards
// late responses without delaying typing, pod refreshes, or log streaming.
func (o options) discoverNamespaces(parent context.Context, workers *sync.WaitGroup) (<-chan []string, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	result := make(chan []string, 1)
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer cancel()
		out, err := kubectl(ctx, "get", "namespaces", "--context="+o.cluster,
			"--request-timeout=5s", "-o", "jsonpath={.items[*].metadata.name}")
		if err != nil {
			result <- nil
			return
		}
		result <- strings.Fields(string(out))
	}()
	return result, cancel
}

// The last list and observed pods remain usable while loading or if RBAC
// prevents listing namespaces. Manual input never depends on discovery.
func (v *view) openNamespaces() {
	current := v.namespace
	if v.all {
		current = "*"
	}
	names := append(v.namespaces, "*", current)
	if v.demo {
		names = append(names, "dev", "staging", "testing")
	}
	for _, r := range v.rows {
		names = append(names, r.namespace)
	}
	slices.Sort(names)
	v.namespaces = slices.Compact(names)
	v.picker = &namespacePicker{index: slices.Index(v.namespaces, current), loading: !v.demo}
}

func (v *view) acceptNamespaces(names []string) {
	p := v.picker
	p.loading = false
	choices := []string{"*"}
	for _, name := range names {
		if len(name) <= 63 && namespaceName.MatchString(name) {
			choices = append(choices, name)
		}
	}
	if len(choices) == 1 {
		p.unavailable = true
		return
	}
	// Keep the keyboard position and any partially typed name intact.
	selected := v.namespaces[p.index]
	slices.Sort(choices)
	v.namespaces = slices.Compact(choices)
	p.index = max(0, slices.Index(v.namespaces, selected))
	v.matchNamespace()
}

func (v *view) matchNamespace() {
	p := v.picker
	if i, found := slices.BinarySearch(v.namespaces, string(p.input)); found {
		p.index = i
	}
}

func (v *view) namespaceKey(e *tcell.EventKey) (quit, refresh bool) {
	p := v.picker
	p.invalid = false
	switch e.Key() {
	case tcell.KeyCtrlC:
		return true, false
	case tcell.KeyEscape:
		v.picker = nil
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(p.input) > 0 {
			p.input = p.input[:len(p.input)-1]
		}
	case tcell.KeyCtrlU:
		p.input = nil
	case tcell.KeyUp, tcell.KeyDown:
		step := 1
		if e.Key() == tcell.KeyUp {
			step = -1
		}
		p.index = (p.index + step + len(v.namespaces)) % len(v.namespaces)
		p.input = []rune(v.namespaces[p.index])
	case tcell.KeyRune:
		// Keep one extra character so overlong names fail validation.
		if len(p.input) < 64 {
			p.input = append(p.input, e.Rune())
		}
	case tcell.KeyEnter:
		name := string(p.input)
		if name != "*" && (len(name) > 63 || !namespaceName.MatchString(name)) {
			p.invalid = true
			return false, false
		}
		v.picker = nil
		scope := v.options
		scope.all = name == "*"
		if !scope.all {
			scope.namespace = name
		}
		if scope == v.options {
			return false, false
		}
		// Clear even the last good snapshot and paused logs before the
		// new scope is displayed. Keep the original context and filters.
		*v = view{options: scope, namespaces: v.namespaces}
		return false, true
	}
	if v.picker != nil {
		v.matchNamespace()
	}
	return false, false
}

func (v *view) namespacePrompt(width int) (label, input, help string) {
	p := v.picker
	status := fmt.Sprintf("%d available", len(v.namespaces)-1)
	if p.loading {
		status = "Loading..."
	} else if p.unavailable {
		status = "List unavailable, using known names"
	}
	label = " NAMESPACE    " + status + "    "
	// Scroll the choices as the user cycles beyond the first screenful.
	start := max(0, p.index-2)
	for start < p.index && len(label)+len(strings.Join(v.namespaces[start:p.index+1], "  "))+6 > width {
		start++
	}
	if start > 0 {
		label += "...  "
	}
	for i := start; i < len(v.namespaces); i++ {
		name := v.namespaces[i]
		if i == p.index && (len(p.input) == 0 || string(p.input) == name) {
			name = "[" + name + "]"
		}
		if i > p.index && len(label)+len(name) > width-4 {
			label += "..."
			break
		}
		label += name + "  "
	}
	value := plain(string(v.picker.input))
	for runewidth.StringWidth(value) > width-5 {
		_, size := utf8.DecodeRuneInString(value)
		value = value[size:]
	}
	input = " > " + value + "_"
	help = " Type a name   Up/Down cycle   * all namespaces   Enter apply   Esc cancel"
	if width < len(help) {
		help = " Up/Down cycle  * all  Enter OK  Esc back"
	}
	if v.picker.invalid {
		help = " Invalid name. Use a-z, 0-9, hyphens or *"
	}
	return
}
