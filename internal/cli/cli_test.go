package cli

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	noPrompt := func(string) string { t.Fatal("unexpected prompt"); return "" }
	o, err := parse("kscale", []string{"-t", "deploy", "web", "--namespace=dev", "0002", "--dry-run"}, noPrompt)
	if err != nil || o.desired != "2" || o.kinds[0] != "deployment" || !o.dryRun || o.namespace != "dev" {
		t.Fatalf("unexpected scale options %+v, %v", o, err)
	}
	o, err = parse("klog", []string{"--tail", "-1", "--", "-worker"}, noPrompt)
	if err != nil || o.search != "-worker" || o.tail != "-1" {
		t.Fatalf("unexpected log options %+v, %v", o, err)
	}
	for _, args := range [][]string{{"--dry-run", "get", "web"}, {"-t", "all", "web"}, {"--exact", "a,b"}, {"web", "2147483648"}, {"-n", "--exact", "web"}, {"web", "-1"}} {
		if _, err := parse("kscale", args, noPrompt); err == nil {
			t.Errorf("accepted invalid arguments %v", args)
		}
	}
}

func TestInvalidResource(t *testing.T) {
	o := options{namespace: "dev", search: "web"}
	for _, row := range []string{"|web||3|2|3|2", "prod|web||3|2|3|2", "dev|web||3", "bad data"} {
		if _, _, err := o.parseRow("deployment", row); err == nil {
			t.Errorf("accepted %q", row)
		}
	}
}

func TestLogs(t *testing.T) {
	var out bytes.Buffer
	a := app{out: &out}
	for _, line := range []string{
		`{"time":"t","msg":"first","level":"INFO","msg":"last"}`,
		`{"time":"t","msg":"message","level":"INFO","extra":[] }`,
		`{"time":"t","msg":"\u001b[0m","level":"INFO"}`,
		`{"time":"t","msg":"oops","level":"INFO"}{}`,
		`{"time":"t","msg":false,"level":"INFO"}`,
	} {
		if got := a.format(line); got != line {
			t.Errorf("changed %q to %q", line, got)
		}
	}
	long := strings.Repeat("x", 128*1024)
	input := long + "\n" + `{"msg":"hello\nworld","time":"now","level":"INFO"}`
	if err := a.stream(strings.NewReader(input)); err != nil {
		t.Fatal(err)
	}
	if out.String() != long+"\n[now] [INFO] - hello\nworld\n" {
		t.Error("long line or final record was lost")
	}
}

func TestChangesRequireConfirmation(t *testing.T) {
	for _, answers := range []string{"", "y\n", "y\ny", "yes\ny\n"} {
		var out bytes.Buffer
		a := app{options: options{tool: "kscale", desired: "0"}, context: "dev cluster",
			in: bufio.NewReader(strings.NewReader(answers)), out: &out, errOut: &out}
		// Block a real kubectl even if the confirmation logic regresses.
		t.Setenv("PATH", t.TempDir())
		if a.change(resource{kind: "deployment", name: "app", replicas: "1", namespace: "dev"}) != 0 || !strings.Contains(out.String(), "Aborted.") {
			t.Errorf("expected cancellation for %q, got %q", answers, out.String())
		}
	}
}

func TestPreview(t *testing.T) {
	args := []string{"delete", "pod", "web", "--context=dev cluster"}
	if got := preview(args); got != "kubectl delete pod web '--context=dev cluster'" {
		t.Fatal(got)
	}
	if args[3] != "--context=dev cluster" {
		t.Fatal("preview changed arguments")
	}
}
