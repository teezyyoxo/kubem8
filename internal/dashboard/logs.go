package dashboard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	logTail      = 100
	maxLineBytes = 4096
)

// Include the pod incarnation so replacing a StatefulSet pod or restarting
// a container reconnects the stream even if the selected name stays the same.
type logTarget struct {
	namespace, name, uid, container, state string
	restarts                               int
}

type logSource func(context.Context, logTarget, func(string)) error

type logFrame struct {
	lines    []string
	finished bool
	failure  string
}

// The producer never waits for the renderer, even while the display is paused.
type logFeed struct {
	stop  context.CancelFunc
	ready chan struct{}
	mu    sync.Mutex
	frame logFrame
	dirty bool
}

func startFeed(parent context.Context, workers *sync.WaitGroup, target logTarget, follow logSource) *logFeed {
	ctx, cancel := context.WithCancel(parent)
	f := &logFeed{stop: cancel, ready: make(chan struct{})}
	workers.Add(1)
	go func() {
		defer workers.Done()
		defer cancel()
		f.run(ctx, target, follow)
	}()
	return f
}

func (f *logFeed) append(line string) {
	line = plain(line)
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.frame.lines) == 0 && f.ready != nil {
		// Give the initial tail a chance to arrive in one batch.
		time.AfterFunc(50*time.Millisecond, func() { close(f.ready) })
	}
	// Drop old records in batches so a busy stream doesn't shift every line.
	if len(f.frame.lines) == 2*logTail {
		copy(f.frame.lines, f.frame.lines[logTail:])
		f.frame.lines = f.frame.lines[:logTail]
	}
	f.frame.lines = append(f.frame.lines, line)
	f.dirty = true
}

func (f *logFeed) run(ctx context.Context, target logTarget, follow logSource) {
	err := follow(ctx, target, f.append)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.frame.finished = true
	if len(f.frame.lines) == 0 && f.ready != nil {
		close(f.ready)
	}
	if err != nil {
		f.frame.failure = plain(err.Error())
	}
	f.dirty = true
}

func (f *logFeed) read(dst *logFrame) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.dirty {
		return false
	}
	lines := f.frame.lines
	dst.lines = append(dst.lines[:0], lines[max(0, len(lines)-logTail):]...)
	dst.failure, dst.finished = f.frame.failure, f.frame.finished
	f.dirty = false
	return true
}

// kubectl can emit a very long record across multiple writes. Keep a bounded
// prefix, discard the remainder through the newline, then resume normally.
type lineWriter struct {
	emit      func(string)
	buf       []byte
	truncated bool
}

func (w *lineWriter) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		line, rest, complete := bytes.Cut(p, []byte{'\n'})
		keep := min(len(line), maxLineBytes-len(w.buf))
		w.buf = append(w.buf, line[:keep]...)
		w.truncated = w.truncated || keep < len(line)
		if complete {
			w.flush()
		}
		p = rest
	}
	return n, nil
}

func (w *lineWriter) flush() {
	text := strings.TrimSuffix(string(w.buf), "\r")
	if w.truncated {
		text += "..."
	}
	w.emit(text)
	w.buf, w.truncated = w.buf[:0], false
}

func (o options) follow(ctx context.Context, t logTarget, emit func(string)) error {
	// Don't start an API request for every row crossed while holding an arrow.
	select {
	case <-time.After(150 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	args := []string{"logs", "--context=" + o.cluster, "--namespace=" + t.namespace,
		"--follow", fmt.Sprintf("--tail=%d", logTail)}
	if t.container != "" {
		args = append(args, "--container="+t.container)
	}
	args = append(args, "--", t.name)
	cmd := exec.CommandContext(ctx, "kubectl", args...)
	cmd.WaitDelay = time.Second
	stdout := &lineWriter{emit: emit}
	var message string
	stderr := &lineWriter{emit: func(s string) {
		if s != "" {
			message = s
		}
	}}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	if len(stdout.buf) > 0 {
		stdout.flush()
	}
	if len(stderr.buf) > 0 {
		stderr.flush()
	}
	if err != nil && message != "" {
		return errors.New(message)
	}
	return err
}
