package dashboard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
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
	t.Setenv("PATH", t.TempDir()) // Never invoke a real cluster during the mock switch.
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
	for ns, count := range map[string]int{"dev": 16, "staging": 12, "testing": 0} {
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

func TestClusterNamespaceDiscovery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell mock")
	}
	dir := t.TempDir()
	script := `#!/bin/sh
[ "$*" = 'get namespaces --context=pinned --request-timeout=5s -o jsonpath={.items[*].metadata.name}' ] || exit 1
[ -z "$DENY_NS" ] || exit 1
printf 'staging dev empty dev\n'
`
	if err := os.WriteFile(filepath.Join(dir, "kubectl"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("DENY_NS", "")
	v := view{options: options{namespace: "dev", cluster: "pinned", search: "api"}}
	v.accept([]row{{namespace: "dev", name: "api"}}, nil)
	v.namespaces = []string{"deleted"}
	var workers sync.WaitGroup
	defer workers.Wait()
	v.openNamespaces()
	names, cancel := v.options.discoverNamespaces(context.Background(), &workers)
	defer cancel()
	for _, r := range "emp" {
		v.namespaceKey(tcell.NewEventKey(tcell.KeyRune, r, 0))
	}
	v.acceptNamespaces(<-names)
	if !slices.Equal(v.namespaces, []string{"*", "dev", "empty", "staging"}) || string(v.picker.input) != "emp" || v.picker.loading {
		t.Fatal(v.namespaces, v.picker)
	}
	v.namespaceKey(tcell.NewEventKey(tcell.KeyDown, 0, 0))
	if string(v.picker.input) != "empty" {
		t.Fatal("missing namespace without matching pods")
	}
	v.namespaceKey(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	t.Setenv("DENY_NS", "1")
	v.openNamespaces()
	names, stop := v.options.discoverNamespaces(context.Background(), &workers)
	defer stop()
	v.acceptNamespaces(<-names)
	if !v.picker.unavailable || !slices.Contains(v.namespaces, "staging") {
		t.Fatal("denied lookup lost the fallback list")
	}
	for _, r := range "qa-1" {
		v.namespaceKey(tcell.NewEventKey(tcell.KeyRune, r, 0))
	}
	if _, refresh := v.namespaceKey(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); !refresh || v.namespace != "qa-1" {
		t.Fatal("denied namespace lookup blocked manual entry")
	}
}

func TestNamespaceChoiceWindow(t *testing.T) {
	v := view{options: options{all: true}}
	v.openNamespaces()
	v.acceptNamespaces([]string{"accounts", "admin", "analytics", "apps", "billing", "dev", "finance", "jobs", "qa", "staging", "tools"})
	v.namespaceKey(tcell.NewEventKey(tcell.KeyUp, 0, 0))
	label, input, _ := v.namespacePrompt(74)
	if !strings.Contains(label, "[tools]") || !strings.Contains(input, "tools") {
		t.Fatalf("selected namespace scrolled out of view: %q %q", label, input)
	}
}
