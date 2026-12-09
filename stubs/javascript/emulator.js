const HINT = `No puzzle to read. Start this program through hth, which sends it a puzzle:
  ./hth test examples -- <the command you just typed>
On Windows, type .\\hth.exe instead of ./hth.`;

function stopWithHint() {
  console.error(HINT);
  process.exit(1);
}

// Started on its own, this program would wait for you to type a puzzle. Say so and stop.
if (process.stdin.isTTY) stopWithHint();

// The puzzle script, without blank lines and comments.
const lines = require("fs")
  .readFileSync(0, "utf8")
  .split("\n")
  .map((line) => line.trim())
  .filter((line) => line !== "" && !line.startsWith("#"));
if (lines.length === 0) stopWithHint();

// The first line is "SIZE n": the number of rows.
const size = parseInt(lines[0].split(/\s+/)[1], 10);

// The tree. tree[r][p] is the bulb in row r, position p. Every bulb starts off ("K").
const tree = [];
for (let r = 0; r < size; r++) {
  tree.push(new Array(r + 1).fill("K"));
}

for (const line of lines.slice(1)) {
  const words = line.split(/\s+/);
  if (words[0] === "SET") {
    // Start here. "SET r p C" paints bulb (r, p) with colour C.
  }
  // Add the other instructions as the puzzles need them.
  // REPEAT and END need more than this loop: see "What your program reads" in docs/spec.md.
}

// Print anything you like while you debug: hth shows it to you.
// hth takes the LAST line you print as your answer, so keep this console.log last.
console.log(tree.map((row) => row.join("")).join(""));
