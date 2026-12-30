package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func (a *app) logs(r resource) int {
	name := r.id()
	if r.kind == "pod" {
		name = r.name
	}
	fmt.Fprintf(a.errOut, "Showing logs for %s in %s\n", r.id(), r.namespace)
	args := []string{"logs", name, "-n", r.namespace, "--tail=" + a.tail}
	cmd := a.kubectl(append(args, a.logArgs...)...)
	if a.raw {
		cmd.Stdout = a.out
		return a.exitCode(cmd.Run())
	}
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return a.exitCode(err)
	}
	if err := cmd.Start(); err != nil {
		return a.exitCode(err)
	}
	// ReadString supports stack traces and single records larger than 64 KiB.
	err = a.stream(pipe)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return a.exitCode(err)
	}
	return a.exitCode(cmd.Wait())
}

func (a *app) stream(in io.Reader) error {
	reader := bufio.NewReader(in)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			if _, e := fmt.Fprintln(a.out, a.format(strings.TrimSuffix(line, "\n"))); e != nil {
				return e
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// Only summarize complete flat records. Preserve unknown shapes and duplicate
// fields so a malformed or nested message cannot silently lose information.
func (a *app) format(line string) string {
	text := strings.TrimSpace(line)
	if !strings.HasPrefix(text, "{") || !strings.HasSuffix(text, "}") {
		return line
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	if _, err := dec.Token(); err != nil {
		return line
	}
	fields := make(map[string]string, 3)
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return line
		}
		name, ok := key.(string)
		if !ok {
			return line
		}
		value, err := dec.Token()
		if err != nil {
			return line
		}
		if _, nested := value.(json.Delim); nested {
			return line
		}
		switch name {
		case "level", "time", "msg":
			s, ok := value.(string)
			if !ok || s == "" || fields[name] != "" || strings.ContainsAny(s, "\x1b\r\b\f\x00") {
				return line
			}
			fields[name] = s
		}
	}
	if end, err := dec.Token(); err != nil || end != json.Delim('}') || dec.InputOffset() != int64(len(text)) || len(fields) != 3 {
		return line
	}
	color := ""
	switch strings.ToUpper(fields["level"]) {
	case "ERROR", "FATAL":
		color = "31"
	case "WARN", "WARNING":
		color = "33"
	case "INFO":
		color = "32"
	}
	return a.paint(fmt.Sprintf("[%s] [%s] - %s", fields["time"], fields["level"], fields["msg"]), color)
}
