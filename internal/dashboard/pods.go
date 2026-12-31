package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Only project the fields needed by the dashboard. The table never retains
// full pod specs, container environments, log records or event messages.
type containerStatus struct {
	Name         string
	Ready        bool
	RestartCount int
	State        struct {
		Waiting, Terminated *struct{ Reason string }
	}
}

type pod struct {
	Metadata struct {
		Namespace, Name, UID string
		DeletionTimestamp    *string
	}
	Spec struct {
		NodeName                   string
		Containers, InitContainers []struct{ Name string }
	}
	Status struct {
		Phase, Reason                            string
		Conditions                               []struct{ Type, Status string }
		ContainerStatuses, InitContainerStatuses []containerStatus
	}
}

type row struct {
	namespace, name, node, state string
	uid                          string
	containers                   []string
	ready, total, restarts       int
	healthy, done                bool
}

func (p pod) summarize() row {
	r := row{namespace: p.Metadata.Namespace, name: p.Metadata.Name, uid: p.Metadata.UID, node: p.Spec.NodeName,
		total: len(p.Spec.Containers), state: p.Status.Phase}
	for _, c := range p.Spec.Containers {
		r.containers = append(r.containers, c.Name)
	}
	for _, c := range p.Spec.InitContainers {
		r.containers = append(r.containers, c.Name)
	}
	if r.state == "" {
		r.state = "Unknown"
	}
	if p.Status.Reason != "" {
		r.state = p.Status.Reason
	}
	var waiting, failed, initializing string
	for _, c := range p.Status.InitContainerStatuses {
		r.restarts += c.RestartCount
		if c.State.Waiting != nil && c.State.Waiting.Reason != "" {
			initializing = "Init:" + c.State.Waiting.Reason
		} else if t := c.State.Terminated; t != nil && t.Reason != "" && t.Reason != "Completed" {
			initializing = "Init:" + t.Reason
		}
	}
	for _, c := range p.Status.ContainerStatuses {
		r.restarts += c.RestartCount
		if c.Ready {
			r.ready++
		}
		if w := c.State.Waiting; w != nil && w.Reason != "" {
			waiting = w.Reason
		}
		if t := c.State.Terminated; t != nil && t.Reason != "" && t.Reason != "Completed" {
			failed = t.Reason
		}
	}
	switch {
	case p.Metadata.DeletionTimestamp != nil:
		r.state = "Terminating"
	case p.Status.Phase == "Succeeded":
		r.state = "Completed"
		r.done = true
	case p.Status.Phase == "Failed": // Keep the pod-level failure reason, such as Evicted.
	case initializing != "":
		r.state = initializing
	case waiting != "":
		r.state = waiting
	case failed != "":
		r.state = failed
	case p.Status.Phase == "Running":
		// Pod readiness gates can keep an otherwise ready set of containers out of service.
		for _, condition := range p.Status.Conditions {
			if condition.Type == "Ready" && condition.Status == "True" && r.total > 0 && r.ready == r.total {
				r.healthy = true
			}
		}
		if !r.healthy {
			r.state = "NotReady"
		}
	}
	return r
}

func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

func kubectl(ctx context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "kubectl", args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
		return nil, fmt.Errorf("%s", plain(strings.TrimSpace(string(exit.Stderr))))
	}
	return out, err
}

// Core health is opt-in. Restricted namespace access must not prevent a
// successful primary pod listing from being displayed.
func (o options) coreSummary(ctx context.Context) string {
	if !o.core {
		return ""
	}
	if o.demo {
		return "Core: 3/3 nodes ready   8/8 kube-system pods ready or completed"
	}
	query := `jsonpath={range .items[*]}{.kind}|{.status.phase}|{.status.conditions[?(@.type=="Ready")].status}|{.metadata.deletionTimestamp}{"\n"}{end}`
	out, err := kubectl(ctx, "get", "nodes,pods", "--context="+o.cluster, "--request-timeout=10s", "-n", "kube-system", "-o", query)
	if err != nil {
		return "Core unavailable: " + err.Error()
	}
	nodes, readyNodes, pods, readyPods := 0, 0, 0, 0
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Split(strings.TrimSuffix(line, "\r"), "|")
		if len(fields) != 4 {
			return "Core unavailable: no usable node or system pod data"
		}
		switch fields[0] {
		case "Node":
			nodes++
			if fields[2] == "True" && fields[3] == "" {
				readyNodes++
			}
		case "Pod":
			pods++
			if (fields[2] == "True" || fields[1] == "Succeeded") && fields[3] == "" {
				readyPods++
			}
		default:
			return "Core unavailable: unknown resource type"
		}
	}
	return fmt.Sprintf("Core: %d/%d nodes ready   %d/%d kube-system pods ready or completed", readyNodes, nodes, readyPods, pods)
}

func (o options) poll(ctx context.Context) ([]row, error) {
	if o.demo {
		return o.filter(demoRows(o.namespace, o.all)), nil
	}
	args := []string{"get", "pods", "--context=" + o.cluster, "--request-timeout=10s", "-o", "json"}
	if o.all {
		args = append(args, "--all-namespaces")
	} else {
		args = append(args, "-n", o.namespace)
	}
	out, err := kubectl(ctx, args...)
	if err != nil {
		return nil, err
	}
	var list struct{ Items []pod }
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("read pod list: %w", err)
	}
	if list.Items == nil {
		return nil, fmt.Errorf("missing pod list in kubectl response")
	}
	rows := make([]row, 0, len(list.Items))
	for _, p := range list.Items {
		r := p.summarize()
		if r.name == "" || r.namespace == "" || (!o.all && r.namespace != o.namespace) {
			return nil, fmt.Errorf("unexpected pod name or namespace in kubectl response")
		}
		rows = append(rows, r)
	}
	return o.filter(rows), nil
}

func (o options) filter(rows []row) []row {
	filtered := rows[:0]
	for _, r := range rows {
		if strings.Contains(r.name, o.search) {
			filtered = append(filtered, r)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		a, b := filtered[i], filtered[j]
		if a.namespace != b.namespace {
			return a.namespace < b.namespace
		}
		return a.name < b.name
	})
	return filtered
}

func demoRows(namespace string, all bool) []row {
	if !all && namespace == "testing" {
		return nil // Demonstrate a discoverable namespace with no pods.
	}
	var rows []row
	for i, name := range []string{"catalog", "checkout", "delivery", "inventory", "payments", "search", "worker"} {
		ns := namespace
		if all || namespace == "dev" || namespace == "staging" {
			ns = []string{"dev", "staging"}[i%2]
			if !all && namespace != ns {
				continue
			}
		}
		for n := 1; n <= 4; n++ {
			r := row{namespace: ns, name: fmt.Sprintf("%s-6f98d97b5c-%02d", name, n),
				containers: []string{"app", "proxy"},
				node:       fmt.Sprintf("node-%02d", (n+i)%3+1), state: "Running", ready: 2, total: 2, healthy: true}
			switch {
			case i == 1 && n == 2:
				r.state, r.ready, r.restarts, r.healthy = "CrashLoopBackOff", 1, 6, false
			case i == 3 && n == 1:
				r.state, r.ready, r.healthy, r.node = "Pending", 0, false, ""
			case i == 6 && n == 4:
				r.state, r.ready, r.healthy, r.done = "Completed", 0, false, true
			}
			rows = append(rows, r)
		}
	}
	return rows
}
