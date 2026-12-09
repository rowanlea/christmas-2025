package stubs

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

var stubScripts = []struct {
	name, script string
	bulbs        int
}{
	{"plain", "# starter stub check\nSIZE 16\n", 136},
	{"messy", "# starter\r\n\r\n   SIZE\t16\r\n", 136},
	{"instructions", "SIZE 3\nFILL G\nSET 0 0 W\n\n# comment\nREPEAT 2\nROTATE\nEND\n", 6},
}

// No script at all is what a stub sees when it is started without hth.
var noScripts = []struct{ name, script string }{
	{"empty", ""},
	{"comments-only", "# nothing here\n\n"},
}

func TestStubs(t *testing.T) {
	python := ""
	for _, name := range []string{"python3", "python"} {
		if _, err := exec.LookPath(name); err == nil {
			python = name
			break
		}
	}

	tests := []struct {
		name    string
		runtime string
		args    []string
		timeout time.Duration
	}{
		{"python", python, []string{"stubs/python/emulator.py"}, 30 * time.Second},
		{"javascript", "node", []string{"stubs/javascript/emulator.js"}, 30 * time.Second},
		{"java", "java", []string{"stubs/java/Emulator.java"}, 60 * time.Second},
		{"csharp", "dotnet", []string{"run", "--project", "stubs/csharp"}, 300 * time.Second},
		{"go", "go", []string{"run", "stubs/go/main.go"}, 120 * time.Second},
	}

	for _, tc := range tests {
		start := func(t *testing.T, script string) (stdout, stderr string, err error) {
			t.Helper()
			if tc.runtime == "" {
				t.Skip("runtime not found on PATH")
			}
			if _, err := exec.LookPath(tc.runtime); err != nil {
				t.Skipf("%s not found on PATH", tc.runtime)
			}
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()
			cmd := exec.CommandContext(ctx, tc.runtime, tc.args...)
			cmd.Dir = ".."
			cmd.Stdin = strings.NewReader(script)
			var out, errb bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &errb
			err = cmd.Run()
			return strings.ReplaceAll(out.String(), "\r\n", "\n"), errb.String(), err
		}

		for _, in := range stubScripts {
			t.Run(tc.name+"/"+in.name, func(t *testing.T) {
				stdout, stderr, err := start(t, in.script)
				if err != nil {
					t.Fatalf("run failed: %v\nstderr: %s", err, stderr)
				}
				// The last line is the answer; C# may print build output before it.
				lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
				if got, want := lines[len(lines)-1], strings.Repeat("K", in.bulbs); got != want {
					t.Fatalf("last stdout line = %q, want %d K", got, in.bulbs)
				}
			})
		}

		for _, in := range noScripts {
			t.Run(tc.name+"/"+in.name, func(t *testing.T) {
				stdout, stderr, err := start(t, in.script)
				if err == nil {
					t.Fatalf("exit was 0, want a failure so hth submits nothing")
				}
				if !strings.Contains(stderr, "hth test examples -- ") {
					t.Fatalf("stderr = %q, want a hint showing how to start it through hth", stderr)
				}
				if strings.Contains(stdout, "K") {
					t.Fatalf("stdout = %q, want no answer", stdout)
				}
			})
		}
	}
}
