package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	"hth/internal/viewer"
)

// outputsDir returns the folder for GIFs and viewer pages; tests replace it.
var outputsDir = defaultOutputsDir

// defaultOutputsDir is the outputs folder beside the hth executable, so the
// files land in the team's copy of the repo wherever hth is run from.
func defaultOutputsDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Join(filepath.Dir(exe), "outputs"), nil
}

// outputPath returns the path of name in the outputs folder, creating the folder.
func outputPath(name string) (string, error) {
	dir, err := outputsDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// openPage opens a saved page in the browser; tests replace it.
var openPage = viewer.Browse

// savePage writes the page to the outputs folder and opens it. It is best
// effort: a failure prints a warning and never changes the exit code.
func savePage(page *viewer.Page, name string, stdout, stderr io.Writer) {
	path, err := outputPath(name)
	if err == nil {
		err = page.Write(path)
	}
	if err != nil {
		fmt.Fprintf(stderr, "hth: viewer: %s\n", oneLine(err.Error()))
		return
	}
	fmt.Fprintf(stdout, "Saved %s\n", path)
	if err := openPage(path); err != nil {
		fmt.Fprintf(stderr, "hth: viewer: %s\n", oneLine(err.Error()))
	}
}

// interruptContext is cancelled by Ctrl-C; tests replace it.
var interruptContext = notifyInterrupt

func notifyInterrupt() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt)
}
