// Package program runs a team's program against a puzzle script.
package program

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Timeout is the time limit for one run of the team's program.
var Timeout = 10 * time.Second

// Run starts argv, feeds it script on stdin and returns the answer: the last
// line the program prints on stdout. Earlier stdout lines are treated as debug
// output and shown on stderr as they arrive, beside the program's own stderr.
// Checking the answer against SIZE is left to tree.Validate.
func Run(ctx context.Context, argv []string, script string, stderr io.Writer) (answer string, err error) {
	if len(argv) == 0 {
		return "", errors.New("no program command given")
	}
	runCtx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, argv[0], argv[1:]...)
	cmd.WaitDelay = time.Second
	shown := &lockedWriter{w: stderr}
	stdout := &answerWriter{shown: shown}
	cmd.Stderr = shown
	cmd.Stdout = stdout
	// A program that fails has printed no answer, so its last line is debug output too.
	defer func() {
		if err != nil {
			stdout.showHeld()
		}
	}()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("could not start %q: %w", argv[0], err)
	}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("could not start %q: %w", argv[0], err)
	}
	// A program may exit without reading its input, so write errors
	// (a broken pipe) are deliberately ignored.
	go func() {
		_, _ = io.WriteString(stdin, script)
		_ = stdin.Close()
	}()

	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("program timed out after %s; nothing submitted", Timeout)
	}
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		if exitErr.ExitCode() == -1 {
			// On Unix, -1 means a signal ended the program; the state names it.
			return "", fmt.Errorf("program killed by %s; nothing submitted", exitErr.ProcessState)
		}
		return "", fmt.Errorf("program exited with code %d; nothing submitted", exitErr.ExitCode())
	}
	if waitErr != nil && !errors.Is(waitErr, exec.ErrWaitDelay) {
		return "", fmt.Errorf("program failed: %w; nothing submitted", waitErr)
	}

	answer, ok := stdout.answer()
	if !ok {
		return "", errors.New("your program printed nothing; print the tree as the last line")
	}
	return answer, nil
}

// lockedWriter lets the program's stderr and its debug lines from stdout,
// which arrive on separate goroutines, share one writer.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// answerWriter holds back the latest non-blank stdout line, because it may be
// the answer, and shows each earlier line as soon as a later one replaces it.
type answerWriter struct {
	shown   io.Writer
	partial []byte
	held    string
	holding bool
}

func (a *answerWriter) Write(p []byte) (int, error) {
	a.partial = append(a.partial, p...)
	for {
		i := bytes.IndexByte(a.partial, '\n')
		if i < 0 {
			return len(p), nil
		}
		a.line(string(a.partial[:i]))
		a.partial = a.partial[i+1:]
	}
}

func (a *answerWriter) line(line string) {
	line = strings.TrimRight(line, " \t\r")
	if line == "" {
		return
	}
	a.showHeld()
	a.held, a.holding = line, true
}

func (a *answerWriter) showHeld() {
	if a.holding {
		fmt.Fprintln(a.shown, a.held)
		a.holding = false
	}
}

// answer returns the last non-blank line. Call it only after the program has exited.
func (a *answerWriter) answer() (string, bool) {
	a.line(string(a.partial))
	a.partial = nil
	return a.held, a.holding
}
