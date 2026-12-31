package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/teezyyoxo/kubem8/internal/dashboard"
)

type app struct {
	options
	in          *bufio.Reader
	out, errOut io.Writer
	context     string
	colors      bool
}

// Run dispatches both argv[0] shortcuts and explicit kubem8 subcommands.
func Run(argv []string, completion string) int {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(argv[0])), ".exe")
	tool, args := name, argv[1:]
	if name == "kubedash" || name == "kd" {
		return dashboard.Run(args)
	}
	if _, alias := help[tool]; !alias {
		if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
			fmt.Println(overview)
			return 0
		}
		if args[0] == "dashboard" || args[0] == "dash" {
			return dashboard.Run(args[1:])
		}
		if args[0] == "completion" {
			if len(args) != 2 || args[1] != "zsh" {
				fmt.Fprintln(os.Stderr, "Usage: kubem8 completion zsh")
				return 2
			}
			fmt.Print(completion)
			return 0
		}
		tool, args = args[0], args[1:]
		name = "kubem8 " + tool
		if shortcut, ok := commands[tool]; ok {
			tool = shortcut
		}
		if _, ok := help[tool]; !ok {
			fmt.Fprintf(os.Stderr, "kubem8: unknown command %q\n%s\n", tool, overview)
			return 2
		}
	}
	a := app{in: bufio.NewReader(os.Stdin), out: os.Stdout, errOut: os.Stderr}
	opts, err := parse(tool, args, a.prompt)
	if err != nil {
		fmt.Fprintf(a.errOut, "%s: %v\nTry %s --help for usage.\n", name, err, name)
		return 2
	}
	if opts.showHelp {
		fmt.Fprintf(a.out, "Usage: %s %s\n%s\n", name, help[tool], sharedHelp)
		return 0
	}
	a.options = opts
	info, err := os.Stdout.Stat()
	a.colors = err == nil && info.Mode()&os.ModeCharDevice != 0 && !opts.noColor && os.Getenv("NO_COLOR") == ""
	if _, err := exec.LookPath("kubectl"); err != nil {
		return a.fail("kubectl was not found in PATH")
	}
	return a.execute()
}

func (a *app) fail(format string, args ...any) int {
	fmt.Fprintf(a.errOut, "%s: %s\n", a.tool, fmt.Sprintf(format, args...))
	return 1
}

func (a *app) prompt(text string) string {
	fmt.Fprint(a.errOut, text)
	line, err := a.in.ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimSpace(line)
}

func (a *app) paint(text, code string) string {
	if a.colors && code != "" {
		return "\033[" + code + "m" + text + "\033[0m"
	}
	return text
}

func (a *app) kubectl(args ...string) *exec.Cmd {
	cmd := exec.Command("kubectl", args...)
	cmd.Stderr = a.errOut
	return cmd
}

func (a *app) exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		return exit.ExitCode()
	}
	return a.fail("%v", err)
}

func (a *app) execute() int {
	if a.tool == "kdel" || (a.tool == "kscale" && !a.get) {
		out, err := a.kubectl("config", "current-context").Output()
		a.context = strings.TrimRight(string(out), "\r\n")
		if err != nil || strings.TrimSpace(a.context) == "" || strings.ContainsAny(a.context, "\r\n") {
			return a.fail("unable to determine the Kubernetes context")
		}
	}
	r, err := a.selectResource()
	if err != nil {
		return a.fail("%v", err)
	}
	switch a.tool {
	case "klog":
		return a.logs(r)
	case "kdescribe":
		fmt.Fprintf(a.errOut, "Describing %s in %s\n", r.id(), r.scope())
		cmd := a.kubectl(r.args("describe")...)
		cmd.Stdout = a.out
		return a.exitCode(cmd.Run())
	case "kscale":
		if _, err := count(r.replicas); err != nil {
			return a.fail("Could not determine current replicas for %s.", r.id())
		}
		if a.get {
			label := "Deployment"
			if r.kind == "statefulset" {
				label = "StatefulSet"
			}
			fmt.Fprintf(a.out, "%s %s in namespace '%s' has %s replicas configured.\n", label, r.name, r.namespace, r.replicas)
			return 0
		}
		if a.desired == "" {
			fmt.Fprintf(a.errOut, "%s in %s currently has %s replicas.\n", r.id(), r.namespace, r.replicas)
			a.desired, err = count(a.prompt("Enter desired replica count: "))
			if err != nil {
				fmt.Fprintln(a.errOut, err)
				return 2
			}
		}
	}
	return a.change(r)
}

var safeArg = regexp.MustCompile(`^[A-Za-z0-9_./:=@+-]+$`)

// Quote only for display. kubectl always receives the original argument slice.
func preview(args []string) string {
	words := []string{"kubectl"}
	for _, s := range args {
		if !safeArg.MatchString(s) {
			s = "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
		}
		words = append(words, s)
	}
	return strings.Join(words, " ")
}

func (a *app) change(r resource) int {
	fmt.Fprintf(a.out, "%s    %s\nNamespace:  %s\nResource:   %s\n", a.paint("Context:", "1"), a.context, r.scope(), r.id())
	if r.details != "" {
		fmt.Fprintf(a.out, "Details:    %s\n", r.details)
	}
	action, question := "delete", "Delete "+r.id()+"?"
	if a.tool == "kscale" {
		action, question = "scale", "Proceed with scaling?"
	}
	args := append(r.args(action), "--context="+a.context)
	if action == "scale" {
		args = append(args, "--current-replicas="+r.replicas, "--replicas="+a.desired)
		fmt.Fprintf(a.out, "Replicas:   %s -> %s\n", r.replicas, a.desired)
		if a.desired == "0" {
			fmt.Fprintln(a.out, a.paint("Warning: This will stop all replicas.", "31"))
		}
	}
	if a.dryRun {
		fmt.Fprintln(a.out, "Dry run. No changes sent.")
		fmt.Fprintln(a.out, preview(args))
		return 0
	}
	confirm := func(q string) bool { return strings.EqualFold(a.prompt(q+" [y/N]: "), "y") }
	if !confirm(question) || (action == "scale" && a.desired == "0" && !confirm("Confirm scaling to zero?")) {
		fmt.Fprintln(a.errOut, "Aborted.")
		return 0
	}
	cmd := a.kubectl(args...)
	cmd.Stdout = a.out
	return a.exitCode(cmd.Run())
}
