package cli

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const overview = `Usage: kubem8 COMMAND [OPTIONS]

  logs        klog        Read or follow logs
  describe    kdescribe   Inspect a resource
  delete      kdel        Preview or confirm deletion
  scale       kscale      Check or change replicas
  dashboard   dash        Monitor pods and follow the selected pod's logs
  completion zsh          Print the Zsh completion file

Examples:
  kubem8 logs checkout -n dev --tail 50 -f
  kubem8 dashboard --demo
  kubem8 scale get checkout -n dev
  kubem8 delete cache -n dev --dry-run

Use kubem8 COMMAND --help for options.`

var commands = map[string]string{
	"logs": "klog", "describe": "kdescribe", "delete": "kdel", "scale": "kscale",
}

var help = map[string]string{
	"klog": `[SEARCH] [OPTIONS]
Read logs from a Pod (default), Deployment, or StatefulSet.
  -A, --all-namespaces    Search all namespaces
  -c, --container NAME    Select a container
  -f, --follow            Stream logs
  -p, --previous          Read the previous container instance
      --tail N            Last N lines (default 1000, -1 for all)
      --raw               Keep the original log output`,
	"kdescribe": `[SEARCH] [OPTIONS]
Describe a Pod or Deployment, or select another kind with --type.
  -A, --all-namespaces    Search all namespaces`,
	"kdel": `[SEARCH] [OPTIONS]
Delete one resource after confirmation. Defaults to a Pod.
      --dry-run           Preview the command without deleting`,
	"kscale": `[get] [SEARCH] [REPLICAS] [OPTIONS]
Check or change replicas for a Deployment or StatefulSet.
Use get with a search term to read the configured count.
      --dry-run           Preview the command without scaling`,
}

const sharedHelp = `  -n, --namespace NAME    Namespace (default: default)
  -t, --type KIND         Limit the search to one resource type
      --exact             Match the entire resource name
      --no-color          Disable colors (also honors NO_COLOR)
  -h, --help              Show this help

Omit the search term to be prompted. Searches are literal and case-sensitive.`

type options struct {
	tool, namespace, search, desired, tail          string
	kinds, logArgs                                  []string
	exact, all, dryRun, get, raw, noColor, showHelp bool
}

var (
	validName     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]*$`)
	exactName     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	containerName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	digits        = regexp.MustCompile(`^[0-9]+$`)
)

func canonicalKind(kind string) string {
	switch strings.ToLower(kind) {
	case "po", "pod", "pods":
		return "pod"
	case "deploy", "deployment", "deployments", "deployment.apps", "deployments.apps":
		return "deployment"
	case "sts", "statefulset", "statefulsets", "statefulset.apps", "statefulsets.apps":
		return "statefulset"
	}
	return kind
}

func count(value string) (string, error) {
	n, err := strconv.ParseUint(value, 10, 31)
	if err != nil {
		return "", fmt.Errorf("replica count must be an integer between 0 and 2147483647")
	}
	return strconv.FormatUint(n, 10), nil
}

// Flags can appear on either side of the search term, just like the Bash CLI.
func parse(tool string, args []string, prompt func(string) string) (options, error) {
	o := options{tool: tool, namespace: "default", tail: "1000"}
	var pos []string
	var kind string
	var explicitNS bool
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if arg == "--" {
			pos = append(pos, args...)
			break
		}
		if !strings.HasPrefix(arg, "-") {
			pos = append(pos, arg)
			continue
		}
		key, value, assigned := strings.Cut(arg, "=")
		switch key {
		case "-n", "--namespace", "-t", "--type", "-c", "--container", "--tail":
			if !assigned {
				if len(args) == 0 {
					return o, fmt.Errorf("expected a value after %s", key)
				}
				value, args = args[0], args[1:]
			}
		default:
			if assigned {
				return o, fmt.Errorf("unexpected value for %s", key)
			}
		}
		switch key {
		case "-h", "--help":
			o.showHelp = true
			return o, nil
		case "--no-color":
			o.noColor = true
		case "--exact":
			o.exact = true
		case "-n", "--namespace", "-t", "--type":
			if !validName.MatchString(value) {
				return o, fmt.Errorf("expected a name after %s", key)
			}
			if key == "-n" || key == "--namespace" {
				explicitNS, o.namespace = true, value
			} else {
				kind = canonicalKind(value)
			}
		case "-A", "--all-namespaces":
			if tool != "kdescribe" && tool != "klog" {
				return o, fmt.Errorf("%s is only available with kdescribe or klog", key)
			}
			o.all = true
		case "--dry-run":
			if tool != "kdel" && tool != "kscale" {
				return o, fmt.Errorf("--dry-run requires delete or scale")
			}
			o.dryRun = true
		default:
			if tool != "klog" {
				return o, fmt.Errorf("unknown option %s", key)
			}
			if err := o.logOption(key, value); err != nil {
				return o, err
			}
		}
	}
	if o.all && explicitNS {
		return o, fmt.Errorf("choose either --namespace or --all-namespaces")
	}
	if strings.EqualFold(kind, "all") {
		return o, fmt.Errorf("select one resource type with -t")
	}
	if tool == "kscale" && len(pos) > 0 && pos[0] == "get" {
		o.get = true
		pos = pos[1:]
		if o.dryRun {
			return o, fmt.Errorf("use --dry-run only when scaling")
		}
	}
	o.kinds = []string{"pod"}
	switch tool {
	case "kscale":
		if kind != "" && kind != "deployment" && kind != "statefulset" {
			return o, fmt.Errorf("use -t deployment or -t statefulset")
		}
		o.kinds = []string{"deployment", "statefulset"}
		if !o.get && len(pos) == 2 {
			n, err := count(pos[1])
			if err != nil {
				return o, err
			}
			o.desired = n
			pos = pos[:1]
		}
	case "kdescribe":
		o.kinds = []string{"pod", "deployment"}
	case "klog":
		if kind != "" && kind != "pod" && kind != "deployment" && kind != "statefulset" {
			return o, fmt.Errorf("use -t pod, -t deployment or -t statefulset")
		}
	}
	if kind != "" {
		o.kinds = []string{kind}
	}
	switch len(pos) {
	case 0:
		o.search = prompt("Enter search string: ")
	case 1:
		o.search = pos[0]
	default:
		return o, fmt.Errorf("too many arguments")
	}
	if strings.TrimSpace(o.search) == "" {
		return o, fmt.Errorf("search term required")
	}
	if o.exact && !exactName.MatchString(o.search) {
		return o, fmt.Errorf("expected a resource name for --exact")
	}
	return o, nil
}

func (o *options) logOption(key, value string) error {
	switch key {
	case "-p", "--previous":
		o.logArgs = append(o.logArgs, "--previous")
	case "-f", "--follow":
		o.logArgs = append(o.logArgs, "--follow")
	case "--raw":
		o.raw = true
	case "--tail":
		if value != "-1" && !digits.MatchString(value) {
			return fmt.Errorf("expected a line count after --tail")
		}
		o.tail = value
	case "-c", "--container":
		if !containerName.MatchString(value) {
			return fmt.Errorf("expected a name after --container")
		}
		o.logArgs = append(o.logArgs, "-c", value)
	default:
		return fmt.Errorf("unknown option %s", key)
	}
	return nil
}
