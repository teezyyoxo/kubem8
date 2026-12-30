package cli

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

type resource struct {
	kind, namespace, name, details, replicas string
}

func (r resource) id() string { return r.kind + "/" + r.name }
func (r resource) scope() string {
	if r.namespace == "" {
		return "(cluster)"
	}
	return r.namespace
}
func (r resource) args(action string) []string {
	args := []string{action, r.kind, r.name}
	if r.namespace != "" {
		args = append(args, "-n", r.namespace)
	}
	return args
}

// Keep this wire format in sync with lib/resources.bash and the shared fixtures.
func query(kind string) string {
	fields := "{.metadata.namespace}|{.metadata.name}|{.metadata.creationTimestamp}"
	switch kind {
	case "pod":
		fields += "|{.status.phase}|{.spec.containers[*].name}|{.status.containerStatuses[*].ready}" +
			"|{.status.containerStatuses[*].restartCount}|{.status.containerStatuses[*].state.waiting.reason}" +
			"|{.status.containerStatuses[*].state.terminated.reason}"
	case "deployment", "statefulset":
		fields += "|{.spec.replicas}|{.status.readyReplicas}|{.status.updatedReplicas}|{.status.availableReplicas}"
	}
	return "jsonpath={range .items[*]}" + fields + `{"\n"}{end}`
}

func first(values ...string) string {
	for _, s := range values {
		if s != "" {
			return s
		}
	}
	return ""
}

func (o options) parseRow(kind, line string) (resource, bool, error) {
	f := strings.Split(line, "|")
	if len(f) < 3 || f[1] == "" {
		return resource{}, false, fmt.Errorf("unexpected kubectl output for %s", kind)
	}
	r := resource{namespace: f[0], name: f[1], kind: kind}
	if !strings.Contains(r.name, o.search) || (o.exact && r.name != o.search) {
		return r, false, nil
	}
	if !o.all && r.namespace != "" && r.namespace != o.namespace {
		return r, false, fmt.Errorf("unexpected namespace %q for %s", r.namespace, r.id())
	}
	if r.namespace == "" && (kind == "pod" || kind == "deployment" || kind == "statefulset") {
		return r, false, fmt.Errorf("missing namespace for %s", r.id())
	}
	switch kind {
	case "pod":
		if len(f) != 9 {
			return r, false, fmt.Errorf("invalid pod data for %s", r.name)
		}
		ready, restarts := 0, 0
		for _, flag := range strings.Fields(f[5]) {
			if flag == "true" {
				ready++
			}
		}
		for _, value := range strings.Fields(f[6]) {
			n, err := strconv.Atoi(value)
			if err == nil {
				restarts += n
			}
		}
		status := first(f[7], f[8], f[3], "Unknown")
		r.details = fmt.Sprintf("%d/%d ready  %s  restarts=%d", ready, len(strings.Fields(f[4])), status, restarts)
	case "deployment", "statefulset":
		if len(f) != 7 {
			return r, false, fmt.Errorf("invalid replica data for %s", r.name)
		}
		r.replicas = f[3]
		r.details = fmt.Sprintf("%s/%s ready  updated=%s", first(f[4], "0"), first(f[3], "?"), first(f[5], "0"))
		if f[6] != "" {
			r.details += "  available=" + f[6]
		}
	}
	if f[2] != "" {
		r.details = strings.TrimSpace(r.details + "  created=" + f[2])
	}
	return r, true, nil
}

func (a *app) selectResource() (resource, error) {
	var matches []resource
	for _, kind := range a.kinds {
		args := []string{"get", kind}
		if a.all {
			args = append(args, "--all-namespaces")
		} else {
			args = append(args, "-n", a.namespace)
		}
		if a.context != "" {
			args = append(args, "--context="+a.context)
		}
		if a.exact {
			args = append(args, "--field-selector=metadata.name="+a.search)
		}
		out, err := a.kubectl(append(args, "-o", query(kind))...).Output()
		if err != nil {
			return resource{}, fmt.Errorf("could not list %s resources. Check the namespace or narrow the search with -t", kind)
		}
		for len(out) > 0 {
			var line []byte
			line, out, _ = bytes.Cut(out, []byte{'\n'})
			line = bytes.TrimSuffix(line, []byte{'\r'})
			if len(line) == 0 {
				continue
			}
			r, ok, err := a.parseRow(kind, string(line))
			if err != nil {
				return resource{}, err
			}
			if ok {
				matches = append(matches, r)
			}
		}
	}
	switch len(matches) {
	case 0:
		where := "namespace '" + a.namespace + "'"
		if a.all {
			where = "all namespaces"
		}
		return resource{}, fmt.Errorf("No matches for '%s' in %s (%s).", a.search, where, strings.Join(a.kinds, " "))
	case 1:
		return matches[0], nil
	}
	fmt.Fprintln(a.errOut, a.paint("Multiple matches found:", "1"))
	fmt.Fprintf(a.errOut, "%3s  %-16s %-36s %s\n", "#", "NAMESPACE", "RESOURCE", "DETAILS")
	for i, r := range matches {
		color := ""
		switch {
		case strings.Contains(r.details, "Error"), strings.Contains(r.details, "BackOff"), strings.Contains(r.details, "Failed"):
			color = "31"
		case strings.Contains(r.details, "Pending"), strings.Contains(r.details, "Unknown"):
			color = "33"
		case strings.Contains(r.details, "Running"):
			color = "32"
		}
		fmt.Fprintf(a.errOut, "%3d  %-16s %-36s %s\n", i+1, r.scope(), r.id(), a.paint(r.details, color))
	}
	choice := a.prompt("Select a number: ")
	n, err := strconv.Atoi(choice)
	if err != nil || n < 1 || n > len(matches) || strconv.Itoa(n) != choice {
		return resource{}, fmt.Errorf("Choose a number from 1 to %d.", len(matches))
	}
	return matches[n-1], nil
}
