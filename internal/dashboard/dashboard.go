// Package dashboard implements the read-only Go terminal monitor.
package dashboard

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"golang.org/x/term"
)

type options struct {
	namespace, search, cluster                      string
	interval                                        int
	noLogs                                          bool
	all, problems, pages, once, noColor, demo, core bool
}

const usage = `Usage: kubem8 dashboard [NAME] [-n NAMESPACE | -A] [OPTIONS]

Monitor pods and follow the selected container's logs. NAME is a literal substring.
  -n, --namespace NAME   Select a namespace (default: default)
  -A, --all-namespaces   Include every namespace
      --core             Also check nodes and kube-system pod readiness
      --interval N       Seconds between pod and log refreshes (default: 5)
      --pages            Start in page mode
      --problems         Show only pods needing attention
      --no-logs          Start with just the pod table
      --once, --plain    Print one pod snapshot without logs and exit
      --demo             Use sample data without contacting kubectl
      --no-color         Disable color

Q quit   R refresh   P toggle pages   U toggle problems
-/+ decrease/increase the shared refresh interval by one second
N namespace   Type a name or * for all, or cycle cluster namespaces with Up/Down
Up/Down or click select   [/] or PgUp/PgDn page   Home/End jump
L toggle logs   C next container   Space pause/resume display`

func parse(args []string) (options, error) {
	var o options
	f := flag.NewFlagSet("dashboard", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	for _, name := range []string{"n", "namespace"} {
		f.StringVar(&o.namespace, name, "default", "")
	}
	for _, name := range []string{"A", "all-namespaces"} {
		f.BoolVar(&o.all, name, false, "")
	}
	f.IntVar(&o.interval, "interval", 5, "")
	f.BoolVar(&o.pages, "pages", false, "")
	f.BoolVar(&o.once, "once", false, "")
	f.BoolVar(&o.once, "plain", false, "")
	f.BoolVar(&o.problems, "problems", false, "")
	f.BoolVar(&o.noLogs, "no-logs", false, "")
	f.BoolVar(&o.noColor, "no-color", false, "")
	f.BoolVar(&o.demo, "demo", false, "")
	f.BoolVar(&o.core, "core", false, "")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if f.NArg() > 0 {
		o.search = f.Arg(0)
		if err := f.Parse(f.Args()[1:]); err != nil {
			return o, err
		}
		if f.NArg() > 0 || strings.TrimSpace(o.search) == "" {
			return o, fmt.Errorf("expected a single nonempty search term")
		}
	}
	named := false
	f.Visit(func(opt *flag.Flag) {
		if opt.Name == "n" || opt.Name == "namespace" {
			named = true
		}
	})
	if named && o.all {
		return o, fmt.Errorf("choose either -n or -A")
	}
	if strings.TrimSpace(o.namespace) == "" || strings.HasPrefix(o.namespace, "-") {
		return o, fmt.Errorf("expected a namespace")
	}
	if o.interval < 1 || o.interval > 86400 {
		return o, fmt.Errorf("--interval must be between 1 and 86400 seconds")
	}
	return o, nil
}

func Run(args []string) int {
	o, err := parse(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Println(usage)
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dashboard:", err)
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	o.noColor = o.noColor || os.Getenv("NO_COLOR") != ""
	o.once = o.once || !term.IsTerminal(int(os.Stdout.Fd())) || !term.IsTerminal(int(os.Stdin.Fd())) || os.Getenv("TERM") == "dumb"
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := o.run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "dashboard:", err)
		return 1
	}
	return 0
}

func (o options) run(ctx context.Context) error {
	if o.demo {
		o.cluster = "sample"
	} else {
		out, err := kubectl(ctx, "config", "current-context")
		if err != nil {
			return fmt.Errorf("current context: %w", err)
		}
		o.cluster = strings.TrimRight(string(out), "\r\n")
		if strings.TrimSpace(o.cluster) == "" || o.cluster != plain(o.cluster) {
			return fmt.Errorf("invalid current context")
		}
	}
	v := view{options: o}
	if o.once {
		rows, err := o.poll(ctx)
		if err != nil {
			return err
		}
		v.accept(rows, nil)
		v.coreLine = o.coreSummary(ctx)
		v.snapshot(os.Stdout)
		return nil
	}
	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("open terminal (try --once): %w", err)
	}
	if err = screen.Init(); err != nil {
		return fmt.Errorf("initialize terminal (try --once): %w", err)
	}
	defer screen.Fini()
	screen.EnableMouse(tcell.MouseButtonEvents)
	return v.watch(ctx, screen, options.poll, o.follow)
}

// Fetch off the UI thread. Schedule the next poll only after the current one
// finishes, so a slow API cannot pile up requests or block the quit key.
func (v *view) watch(parent context.Context, screen tcell.Screen, poll func(options, context.Context) ([]row, error), follow logSource) error {
	ctx, cancel := context.WithCancel(parent)
	events := make(chan tcell.Event, 16)
	go screen.ChannelEvents(events, ctx.Done())
	type result struct {
		rows     []row
		coreLine string
		err      error
	}
	var done <-chan result
	var stopPoll context.CancelFunc
	var names <-chan []string
	var stopNames context.CancelFunc
	var workers sync.WaitGroup
	var active logTarget
	var feed *logFeed
	var initialLogs <-chan struct{}
	defer func() {
		cancel()
		workers.Wait()
	}()
	start := func() {
		// A namespace change can supersede an in-flight poll. Give each
		// request its own channel so a late result cannot cross scopes.
		if stopPoll != nil {
			stopPoll()
		}
		request, finish := context.WithCancel(ctx)
		stopPoll = finish
		scope := v.options
		results := make(chan result, 1)
		done = results
		v.loading = true
		workers.Add(1)
		go func() {
			defer workers.Done()
			defer finish()
			rows, err := poll(scope, request)
			sample := result{rows: rows, err: err}
			if err == nil {
				sample.coreLine = scope.coreSummary(request)
			}
			results <- sample
		}()
	}
	var next <-chan time.Time
	start()
	v.draw(screen)
	for {
		retry := false
		showLogs := false
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-initialLogs:
			initialLogs = nil
			showLogs = true
		case list := <-names:
			v.acceptNamespaces(list)
			names, stopNames = nil, nil
		case e, ok := <-events:
			if !ok {
				return nil
			}
			_, height := screen.Size()
			wasOpen, wasPaused := v.picker != nil, v.paused
			oldInterval := v.interval
			quit, refresh := v.navigate(e, height)
			if quit {
				return nil
			}
			if !wasOpen && v.picker != nil && v.picker.loading {
				names, stopNames = v.options.discoverNamespaces(ctx, &workers)
			} else if v.picker == nil && stopNames != nil {
				stopNames()
				names, stopNames = nil, nil
			}
			showLogs = wasPaused && !v.paused
			retry = refresh && v.logs.finished
			if (refresh || oldInterval != v.interval) && !v.loading {
				next = nil
				start()
			}
		case sample := <-done:
			v.accept(sample.rows, sample.err)
			v.coreLine = sample.coreLine
			initialLogs = nil
			showLogs = true
			next = time.After(time.Duration(v.interval) * time.Second)
		case <-next:
			next = nil
			start()
		}
		target := v.target(screen.Size())
		if retry || target != active {
			if feed != nil {
				feed.stop()
				feed, initialLogs = nil, nil
			}
			active, v.logs, v.paused = target, logFrame{}, false
			showLogs = true
			if target.name != "" && !v.demo {
				// Each selection owns its buffer. Late lines from a canceled
				// process can never appear under a different pod's name.
				feed = startFeed(ctx, &workers, target, follow)
				initialLogs = feed.ready
				showLogs = false
			}
		}
		// Keep reading kubectl continuously, but publish new records in the
		// same frame as the pod poll. Selection and resume are immediate.
		if showLogs && !v.paused && target.name != "" {
			if v.demo {
				v.logs = demoLogs(target, v.updated, v.interval)
			} else if feed != nil && feed.read(&v.logs) {
				initialLogs = nil
			}
		}
		v.draw(screen)
	}
}
