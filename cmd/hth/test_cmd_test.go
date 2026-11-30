package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hth/internal/program/programtest"
)

func TestHthTestReportsFailures(t *testing.T) {
	fake := programtest.FakePath(t)
	examples, err := filepath.Abs("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	var out, errb bytes.Buffer
	code := run([]string{"test", examples, "--", fake, "echo-k"}, &out, &errb)
	if code != 1 {
		t.Fatalf("exit = %d, want 1; stderr: %s", code, errb.String())
	}
	s := strings.TrimSpace(out.String())
	if !strings.Contains(s, "0/1 passed") {
		t.Errorf("stdout = %q", s)
	}
	if !strings.Contains(s, "FAIL worked-example: wrong bulbs at (0,0)") {
		t.Errorf("missing diff line in %q", s)
	}
	for _, name := range []string{"hth-test-worked-example.gif", "hth-test.html"} {
		if _, err := os.Stat(filepath.Join("outputs", name)); err != nil {
			t.Errorf("%s not written: %v", name, err)
		}
	}
}
