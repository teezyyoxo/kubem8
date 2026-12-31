package dashboard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestLogSelection(t *testing.T) {
	s := simulation(t)
	s.SetSize(100, 24)
	v := view{options: options{all: true}}
	a := row{namespace: "dev", name: "api", uid: "a", containers: []string{"app", "proxy"}, healthy: true}
	b := row{namespace: "test", name: "api", uid: "b", containers: []string{"web", "init"}}
	v.accept([]row{a, b}, nil)
	key := func(r rune) { v.navigate(tcell.NewEventKey(tcell.KeyRune, r, 0), 24) }
	first, _ := v.layout(24)
	v.navigate(tcell.NewEventMouse(5, first+1, tcell.Button1, 0), 24)
	key('c')
	target := v.target(s.Size())
	if target.namespace != "test" || target.container != "init" {
		t.Fatal("mouse selection or container switch failed", target)
	}
	v.logs.lines = []string{"sample log"}
	key(' ')
	v.draw(s)
	if !v.paused || !strings.Contains(v.logHeader(100), "PAUSED") {
		t.Fatal("pause failed")
	}
	key(' ')
	if v.paused {
		t.Fatal("resume failed")
	}
	v.accept([]row{b, a}, nil)
	if v.target(s.Size()) != target || v.selected != 0 {
		t.Fatal("reordered poll moved selection")
	}
	v.accept(nil, errors.New("offline"))
	if v.target(s.Size()) != target {
		t.Fatal("failed poll disconnected logs")
	}
	key('u')
	if v.target(s.Size()) != target || len(v.shown) != 1 {
		t.Fatal("filter should preserve matching pod")
	}
	b.restarts++
	v.accept([]row{a, b}, nil)
	if v.target(s.Size()) == target {
		t.Fatal("restart should reconnect")
	}
	b.uid = "replacement"
	v.accept([]row{a, b}, nil)
	if next := v.target(s.Size()); next.uid != b.uid || next.container != "web" {
		t.Fatal("replacement should select its first container", next)
	}
	key('l')
	if v.target(s.Size()).name != "" {
		t.Fatal("hidden logs should stop")
	}
	key('l')
	if v.target(100, 14).name != "" || v.target(41, 24).name != "" {
		t.Fatal("hidden pane on a small screen should stop streaming")
	}
	v.accept([]row{a}, nil)
	if v.target(s.Size()).name != "" {
		t.Fatal("empty filter kept streaming")
	}
}

func TestLogWrap(t *testing.T) {
	v := view{logs: logFrame{lines: []string{"old", "abcde12345", "end"}}}
	if got := strings.Join(v.logRows(5, 3), "|"); got != "abcde|12345|end" {
		t.Fatal(got)
	}
	if got := strings.Join(v.logRows(5, 2), "|"); got != "12345|end" {
		t.Fatal(got)
	}
}

func TestWatchCancelsOldLogs(t *testing.T) {
	s := simulation(t)
	s.SetSize(100, 24)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	v := view{options: options{interval: 5, demo: true}}
	poll := func(options, context.Context) ([]row, error) {
		return []row{{name: "first"}, {name: "second"}}, nil
	}
	stopped := make(chan string, 2)
	follow := func(ctx context.Context, target logTarget, emit func(string)) error {
		if target.name == "first" {
			s.InjectKey(tcell.KeyDown, 0, 0)
		} else {
			s.InjectKey(tcell.KeyRune, 'q', 0)
		}
		<-ctx.Done()
		emit("late record")
		stopped <- target.name
		return ctx.Err()
	}
	if err := v.watch(ctx, s, poll, follow); err != nil {
		t.Fatal(err)
	}
	if len(stopped) != 2 || <-stopped == <-stopped || v.current().name != "second" || len(v.logs.lines) != 0 {
		t.Fatal("switching and quitting must reap both streams without mixing lines")
	}
}

func TestLogTail(t *testing.T) {
	var feed logFeed
	var frame logFrame
	for i := 0; i <= 3*logTail; i++ {
		feed.append(fmt.Sprint(i))
	}
	if !feed.read(&frame) || len(frame.lines) != logTail || frame.lines[0] != fmt.Sprint(2*logTail+1) || feed.read(&frame) {
		t.Fatal("expected only the newest records and no idle redraw")
	}
	w := &lineWriter{emit: feed.append}
	fmt.Fprint(w, strings.Repeat("x", maxLineBytes))
	fmt.Fprint(w, "more\nok\x1b[2J\r")
	fmt.Fprint(w, "\n")
	feed.read(&frame)
	if got := frame.lines[logTail-2:]; got[0] != strings.Repeat("x", maxLineBytes)+"..." || got[1] != "ok [2J" {
		t.Fatal("failed to bound long lines or strip controls")
	}
}

func TestFollowKubectl(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell mock")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\"\nprintf 'final line'\necho 'pods/log forbidden' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "kubectl"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	o := options{cluster: "pinned"}
	var feed logFeed
	feed.run(context.Background(), logTarget{namespace: "dev", name: "pod-1", container: "web"}, o.follow)
	var frame logFrame
	feed.read(&frame)
	want := "logs --context=pinned --namespace=dev --follow --tail=100 --container=web -- pod-1"
	if !frame.finished || frame.failure != "pods/log forbidden" || len(frame.lines) != 2 || frame.lines[0] != want || frame.lines[1] != "final line" {
		t.Fatal("unexpected invocation or lost output", frame)
	}
}
