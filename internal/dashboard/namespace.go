package dashboard

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

type namespacePicker struct {
	input   []rune
	index   int
	invalid bool
}

var namespaceName = regexp.MustCompile("^[a-z0-9]([-a-z0-9]*[a-z0-9])?$")

// Offer names already seen in this session. A user with access to a single
// namespace should never need cluster-wide namespace list permissions.
func (v *view) openNamespaces() {
	current := v.namespace
	if v.all {
		current = "*"
	}
	names := append(v.namespaces, "*", current)
	if v.demo {
		names = append(names, "dev", "staging")
	}
	for _, r := range v.rows {
		names = append(names, r.namespace)
	}
	slices.Sort(names)
	v.namespaces = slices.Compact(names)
	v.picker = &namespacePicker{index: slices.Index(v.namespaces, current)}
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
	return false, false
}

func (v *view) namespacePrompt(width int) (label, input, help string) {
	names := v.namespaces[:min(6, len(v.namespaces))]
	label = " NAMESPACE    Known: " + strings.Join(names, "  ")
	if len(names) < len(v.namespaces) {
		label += "  ..."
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
