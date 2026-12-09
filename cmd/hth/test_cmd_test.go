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

func TestHthTestExplainsAnAnswerThatIsNotTheLastLine(t *testing.T) {
	fake := programtest.FakePath(t)
	examples, err := filepath.Abs("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	var out, errb bytes.Buffer
	run([]string{"test", examples, "--", fake, "debug-after"}, &out, &errb)
	want := `FAIL worked-example: answer has 9 characters, expected 6 for SIZE 3. hth takes the last line your program prints as the answer, and that line was "all done!"`
	if !strings.Contains(out.String(), want) {
		t.Errorf("stdout = %q\nwant it to contain %q", out.String(), want)
	}
	if !strings.Contains(errb.String(), "KKK") {
		t.Errorf("stderr = %q, want the earlier line shown", errb.String())
	}
}

func TestCheckAnswerShortensALongLastLine(t *testing.T) {
	err := checkAnswer(strings.Repeat("K", 200), 3)
	want := `answer has 200 characters, expected 6 for SIZE 3. hth takes the last line your program prints as the answer, and that line was "` + strings.Repeat("K", 60) + `…"`
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v\nwant %s", err, want)
	}
	if err := checkAnswer("RRGRGW", 3); err != nil {
		t.Fatalf("valid answer refused: %v", err)
	}
}
