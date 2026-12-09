package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const hint = `No puzzle to read. Start this program through hth, which sends it a puzzle:
  ./hth test examples -- <the command you just typed>
On Windows, type .\hth.exe instead of ./hth.`

func stopWithHint() {
	fmt.Fprintln(os.Stderr, hint)
	os.Exit(1)
}

func main() {
	// Started on its own, this program would wait for you to type a puzzle. Say so and stop.
	if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		stopWithHint()
	}

	// The puzzle script, without blank lines and comments.
	input, _ := io.ReadAll(os.Stdin)
	var lines []string
	for _, raw := range strings.Split(string(input), "\n") {
		line := strings.TrimSpace(raw)
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		stopWithHint()
	}

	// The first line is "SIZE n": the number of rows.
	size, _ := strconv.Atoi(strings.Fields(lines[0])[1])

	// The tree. tree[r][p] is the bulb in row r, position p. Every bulb starts off ('K').
	tree := make([][]byte, size)
	for r := range tree {
		tree[r] = []byte(strings.Repeat("K", r+1))
	}

	for _, line := range lines[1:] {
		words := strings.Fields(line)
		switch words[0] {
		case "SET":
			// Start here. "SET r p C" paints bulb (r, p) with colour C.
		}
		// Add the other instructions as the puzzles need them.
		// REPEAT and END need more than this loop: see "What your program reads" in docs/spec.md.
	}

	// Print anything you like while you debug: hth shows it to you.
	// hth takes the LAST line you print as your answer, so keep this Println last.
	var answer strings.Builder
	for _, row := range tree {
		answer.Write(row)
	}
	fmt.Println(answer.String())
}
