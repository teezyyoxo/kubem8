package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestFlags(t *testing.T) {
	o, err := parse([]string{"--pages", "checkout", "-n", "dev", "--interval", "3", "--no-logs"})
	if err != nil || o.namespace != "dev" || !o.pages || !o.noLogs || o.interval != 3 || o.search != "checkout" {
		t.Fatal(o, err)
	}
	for _, args := range [][]string{{"-n", "dev", "-A"}, {"--interval", "0"}, {"--interval", "-1"}, {"--interval", "1.5"}, {"--namespace", "--demo"}, {"one", "two"}} {
		if _, err := parse(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestPodStates(t *testing.T) {
	for _, tc := range []struct {
		status, state string
		ready, done   bool
		restarts      int
	}{
		{`{"phase":"Running","conditions":[{"type":"Ready","status":"True"}],"containerStatuses":[{"ready":true,"restartCount":3}]}`, "Running", true, false, 3},
		{`{"phase":"Running","containerStatuses":[{"ready":true}]}`, "NotReady", false, false, 0},
		{`{"phase":"Pending","initContainerStatuses":[{"state":{"waiting":{"reason":"CrashLoopBackOff"}},"restartCount":1}]}`, "Init:CrashLoopBackOff", false, false, 1},
		{`{"phase":"Running","containerStatuses":[{"state":{"waiting":{"reason":"ImagePullBackOff"}}}]}`, "ImagePullBackOff", false, false, 0},
		{`{"phase":"Failed","reason":"Evicted"}`, "Evicted", false, false, 0},
		{`{"phase":"Succeeded"}`, "Completed", false, true, 0},
	} {
		var p pod
		if err := json.Unmarshal([]byte(`{"spec":{"containers":[{"name":"web"}]},"status":`+tc.status+"}"), &p); err != nil {
			t.Fatal(err)
		}
		r := p.summarize()
		if r.state != tc.state || r.healthy != tc.ready || r.done != tc.done || r.restarts != tc.restarts {
			t.Errorf("unexpected state %+v", r)
		}
		now := "now"
		p.Metadata.DeletionTimestamp = &now
		if p.summarize().state != "Terminating" {
			t.Error("missing deletion state")
		}
	}
}

func simulation(t *testing.T) tcell.SimulationScreen {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	s.SetSize(96, 14)
	return s
}

func TestViewport(t *testing.T) {
	s := simulation(t)
	v := view{options: options{demo: true, namespace: "default", interval: 5}}
	v.accept(demoRows("default", false), nil)
	v.draw(s)
	key := func(k tcell.Key, r rune) { v.navigate(tcell.NewEventKey(k, r, 0), 14); v.draw(s) }
	key(tcell.KeyRune, 'p')
	key(tcell.KeyDown, 0)
	if v.offset != 8 {
		t.Fatal("page down", v.offset)
	}
	v.accept(demoRows("default", false), nil)
	v.draw(s)
	if v.offset != 8 {
		t.Fatal("refresh reset position")
	}
	key(tcell.KeyEnd, 0)
	if v.offset != 24 {
		t.Fatal("end", v.offset)
	}
	key(tcell.KeyRune, 'u')
	if v.offset != 0 {
		t.Fatal("filter failed to reset view")
	}
	summary, rows := v.summary()
	if !strings.Contains(summary, "2 need attention") || len(rows) != 2 {
		t.Fatal(summary, len(rows))
	}
	v.accept(nil, errors.New("offline"))
	v.draw(s)
	cells, width, _ := s.GetContents()
	var text strings.Builder
	for _, cell := range cells[3*width : 4*width] {
		text.WriteString(string(cell.Runes))
	}
	if !strings.Contains(text.String(), "STALE: offline") || len(v.rows) != 28 {
		t.Fatal("missing stale snapshot", text.String())
	}
	v.accept(nil, nil)
	v.draw(s)
	if v.failure != "" || v.empty() != "No matching pods." {
		t.Fatal("did not recover")
	}
}

func TestQuitDuringPoll(t *testing.T) {
	s := simulation(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	v := view{options: options{interval: 5}}
	err := v.watch(ctx, s, func(_ options, ctx context.Context) ([]row, error) {
		s.InjectKey(tcell.KeyRune, 'Q', 0)
		<-ctx.Done()
		return nil, ctx.Err()
	}, nil)
	if err != nil {
		t.Fatal("quit did not cancel poll", err)
	}
}
