package dashboard

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardSpacing(t *testing.T) {
	s := simulation(t)
	v := view{options: options{all: true, demo: true, core: true, interval: 5}}
	v.accept(demoRows("", true), nil)
	v.coreLine = v.coreSummary(context.Background())
	v.logs = demoLogs(v.target(110, 36), v.updated, v.interval)
	for _, h := range []int{15, 19, 24, 36} {
		for _, hidden := range []bool{false, true} {
			s.SetSize(110, h)
			v.noLogs = hidden
			v.draw(s)
			panes := v.layout(h)
			cells, width, _ := s.GetContents()
			line := func(y int) string {
				var b strings.Builder
				for _, cell := range cells[y*width : (y+1)*width] {
					b.WriteString(string(cell.Runes))
				}
				return strings.TrimSpace(b.String())
			}
			header := panes.firstPod - 1
			if !strings.Contains(line(header), "NAMESPACE/POD") || line(header-1) != "" || !strings.HasPrefix(line(panes.firstPod), ">") {
				t.Fatalf("missing table gap or selection at height %d, hidden=%t", h, hidden)
			}
			top := header
			if !hidden {
				top = panes.logHeader
				if !strings.Contains(line(top), "LOGS") || line(header-2) == "" {
					t.Fatalf("log area misplaced at height %d", h)
				}
			}
			if line(top-1) != "" || !strings.Contains(line(top-2), "[CORE]") {
				t.Fatalf("missing core gap at height %d", h)
			}
			if h >= 24 && (!strings.Contains(line(1), "POD DASHBOARD") || !strings.Contains(line(8), "CrashLoopBackOff") || line(h-2) != "") {
				t.Fatal("missing expanded summary or footer gap")
			}
		}
	}
}

func TestDemoSharedClock(t *testing.T) {
	v := view{options: options{interval: 5}}
	target := logTarget{name: "api-1"}
	for _, key := range []rune{'-', '-', '+'} {
		v.navigate(tcell.NewEventKey(tcell.KeyRune, key, 0), 30)
	}
	if v.interval != 4 {
		t.Fatal(v.interval)
	}
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	lines := demoLogs(target, now, v.interval).lines
	if !strings.HasPrefix(lines[len(lines)-1], "12:00:00") || !strings.HasPrefix(lines[len(lines)-2], "11:59:56") {
		t.Fatal("demo log records must use the pod refresh timestamp and interval")
	}
}

// Observe the actual UI frame on the event loop, without concurrent access
// to view or assumptions about how fast the worker goroutines start.
type observedScreen struct {
	tcell.SimulationScreen
	observe func()
}

func (s observedScreen) Show() {
	s.SimulationScreen.Show()
	s.observe()
}

func TestPublishLogsOnPodRefresh(t *testing.T) {
	s := simulation(t)
	s.SetSize(105, 30)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	v := view{options: options{interval: 30}}
	next := make(chan struct{})
	pollCount := 0
	poll := func(options, context.Context) ([]row, error) {
		pollCount++
		return []row{{name: "web", node: string(rune('a' + pollCount - 1))}}, nil
	}
	follow := func(ctx context.Context, _ logTarget, emit func(string)) error {
		emit("first")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-next:
			emit("second")
			s.InjectKey(tcell.KeyRune, 'p', 0)
		}
		<-ctx.Done()
		return ctx.Err()
	}
	stage := 0
	screen := observedScreen{s, func() {
		switch {
		case stage == 0 && len(v.logs.lines) > 0:
			stage++
			close(next)
		case stage == 1 && v.pages:
			if len(v.logs.lines) != 1 || v.current().node != "a" {
				t.Error("a navigation redraw published a pending log line")
			}
			stage++
			s.InjectKey(tcell.KeyRune, 'r', 0)
		case stage == 2 && v.current().node == "b":
			if len(v.logs.lines) != 2 || v.logs.lines[1] != "second" {
				t.Error("pod and log snapshots were not published together")
			}
			stage++
			s.InjectKey(tcell.KeyRune, 'q', 0)
		}
	}}
	if err := v.watch(ctx, screen, poll, follow); err != nil || stage != 3 {
		t.Fatal(stage, err)
	}
}
