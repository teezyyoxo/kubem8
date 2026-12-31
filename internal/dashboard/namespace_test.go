package dashboard

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestNamespacePicker(t *testing.T) {
	v := view{options: options{demo: true, cluster: "sample", all: true, search: "checkout", problems: true, pages: true}}
	v.accept(demoRows("", true), nil)
	v.logs.lines = []string{"old namespace"}
	v.paused = true
	key := func(k tcell.Key) bool {
		_, refresh := v.navigate(tcell.NewEventKey(k, 0, 0), 24)
		return refresh
	}
	typeKeys := func(s string) {
		for _, r := range s {
			if quit, _ := v.navigate(tcell.NewEventKey(tcell.KeyRune, r, 0), 24); quit {
				t.Fatal("typing a namespace triggered quit")
			}
		}
	}
	typeKeys("Nqa")
	if quit, _ := v.navigate(tcell.NewEventKey(tcell.KeyEscape, 0, 0), 24); quit || v.picker != nil || !v.all || !v.paused {
		t.Fatal("escape must leave the original scope intact")
	}
	typeKeys("n")
	for _, name := range []string{"", "-A", "dev-", "two words", strings.Repeat("a", 64)} {
		typeKeys(name)
		if key(tcell.KeyEnter) || v.picker == nil || !v.picker.invalid || !v.all {
			t.Fatalf("accepted %q", name)
		}
		key(tcell.KeyCtrlU)
	}
	typeKeys("staging")
	if !key(tcell.KeyEnter) || v.namespace != "staging" || v.all || v.picker != nil || !v.pages || !v.problems || v.search != "checkout" || v.cluster != "sample" {
		t.Fatal("scope or filters", v.options)
	}
	v.accept(nil, errors.New("denied"))
	if len(v.rows) != 0 || len(v.logs.lines) != 0 || v.paused || !v.updated.IsZero() {
		t.Fatal("previous scope leaked on error")
	}
	typeKeys("n")
	key(tcell.KeyUp)
	if !key(tcell.KeyEnter) || v.namespace != "dev" {
		t.Fatal("did not retain known namespaces")
	}
	typeKeys("n*")
	if !key(tcell.KeyEnter) || !v.all {
		t.Fatal("failed to switch to all namespaces")
	}
}

func TestNamespaceDuringPollAndLogs(t *testing.T) {
	s := simulation(t)
	s.SetSize(100, 24)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	v := view{options: options{namespace: "slow", interval: 30, cluster: "test"}}
	switchTo := func(name string) {
		for _, r := range "n" + name {
			s.InjectKey(tcell.KeyRune, r, 0)
		}
		s.InjectKey(tcell.KeyEnter, 0, 0)
	}
	poll := func(scope options, ctx context.Context) ([]row, error) {
		if scope.namespace == "slow" {
			switchTo("dev")
			<-ctx.Done()
		}
		return []row{{name: "api", namespace: scope.namespace}}, nil
	}
	stopped := make(chan struct{})
	follow := func(ctx context.Context, target logTarget, emit func(string)) error {
		switch target.namespace {
		case "dev":
			switchTo("qa")
			<-ctx.Done()
			emit("late dev record")
			close(stopped)
		case "qa":
			select {
			case <-stopped:
				s.InjectKey(tcell.KeyRune, 'q', 0)
			case <-ctx.Done():
			}
		default:
			t.Errorf("unexpected scope: %s", target.namespace)
		}
		return nil
	}
	if err := v.watch(ctx, s, poll, follow); err != nil {
		t.Fatal(err)
	}
	if v.current().namespace != "qa" || len(v.logs.lines) != 0 {
		t.Fatal("stale results crossed namespace boundary")
	}
}

func TestDemoNamespaceScope(t *testing.T) {
	for ns, count := range map[string]int{"dev": 16, "staging": 12} {
		rows := demoRows(ns, false)
		if len(rows) != count {
			t.Fatal(ns, len(rows))
		}
		for _, r := range rows {
			if r.namespace != ns {
				t.Fatal("wrong namespace", r)
			}
		}
	}
}
