import sys

HINT = """No puzzle to read. Start this program through hth, which sends it a puzzle:
  ./hth test examples -- <the command you just typed>
On Windows, type .\\hth.exe instead of ./hth."""

# Started on its own, this program would wait for you to type a puzzle. Say so and stop.
if sys.stdin.isatty():
    sys.exit(HINT)

# The puzzle script, without blank lines and comments.
lines = [line.strip() for line in sys.stdin.read().splitlines()]
lines = [line for line in lines if line and not line.startswith("#")]
if not lines:
    sys.exit(HINT)

# The first line is "SIZE n": the number of rows.
size = int(lines[0].split()[1])

# The tree. tree[r][p] is the bulb in row r, position p. Every bulb starts off ("K").
tree = [["K"] * (r + 1) for r in range(size)]

for line in lines[1:]:
    words = line.split()
    if words[0] == "SET":
        # Start here. "SET r p C" paints bulb (r, p) with colour C.
        pass
    # Add the other instructions as the puzzles need them.
    # REPEAT and END need more than this loop: see "What your program reads" in docs/spec.md.

# Print anything you like while you debug: hth shows it to you.
# hth takes the LAST line you print as your answer, so keep this print last.
print("".join("".join(row) for row in tree))
