package dashboard

import (
	"fmt"
	"strings"
	"time"
)

// Keep the demo independent of kubeconfig, kubectl and the network.
func demoLogs(t logTarget, now time.Time, interval int) logFrame {
	var frame logFrame
	emit := func(line string) { frame.lines = append(frame.lines, line) }
	if t.state == "Pending" {
		emit("Waiting for a node assignment. No container logs yet.")
		frame.finished = true
		return frame
	}
	service, _, _ := strings.Cut(t.name, "-")
	// Different replicas of a service should have different requests.
	replica := int64(t.name[len(t.name)-1] - '0')
	if t.state == "Completed" {
		emit(now.Add(-time.Minute).Format("15:04:05") + "  INFO   Processing 120 queued jobs")
		emit(now.Format("15:04:05") + "  INFO   Batch complete   processed=120   failed=0")
		frame.finished = true
		return frame
	}
	step := int64(max(1, interval))
	line := func(at time.Time) {
		n := at.Unix()/step + 127*replica
		ms := n*7%41 + 2
		var message string
		switch {
		case t.container == "proxy":
			message = fmt.Sprintf("INFO   upstream=%s:8080   status=200   latency=%dms   bytes=%d", service, ms, 512+n%3072)
		case t.state == "CrashLoopBackOff":
			message = []string{
				"INFO   Starting checkout   listen=:8080",
				"INFO   Opening connection to orders-db:5432",
				"WARN   Database connection timed out   retry=1/2",
				"WARN   Database connection timed out   retry=2/2",
				"ERROR  Startup failed   orders-db:5432 unreachable   exit=1",
			}[n%5]
		case service == "worker":
			message = fmt.Sprintf("INFO   Processed job=%d   queue=dispatch   elapsed=%dms", n%100000, ms)
		case n%11 == 0:
			message = fmt.Sprintf("WARN   Slow query   service=%s   duration=%dms   threshold=250ms", service, 325+ms)
		case n%5 == 0:
			message = fmt.Sprintf("INFO   Refreshed %s cache   entries=%d   elapsed=%dms", service, 120+n%9, ms)
		default:
			message = fmt.Sprintf("INFO   GET /v1/%s/%d   200 OK   %2dms   request=%06x", service, 100+n%900, ms, n%0xffffff)
		}
		emit(at.Format("15:04:05") + "  " + message)
	}
	for i := logTail - 1; i >= 0; i-- {
		line(now.Add(-time.Duration(i) * time.Duration(step) * time.Second))
	}
	return frame
}
