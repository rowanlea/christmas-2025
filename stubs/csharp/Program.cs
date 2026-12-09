const string Hint = """
    No puzzle to read. Start this program through hth, which sends it a puzzle:
      ./hth test examples -- <the command you just typed>
    On Windows, type .\hth.exe instead of ./hth.
    """;

// Started on its own, this program would wait for you to type a puzzle. Say so and stop.
if (!Console.IsInputRedirected) return StopWithHint();

// The puzzle script, without blank lines and comments.
var lines = Console.In.ReadToEnd()
    .Split('\n')
    .Select(line => line.Trim())
    .Where(line => line.Length > 0 && !line.StartsWith('#'))
    .ToList();
if (lines.Count == 0) return StopWithHint();

// The first line is "SIZE n": the number of rows.
var size = int.Parse(Words(lines[0])[1]);

// The tree. tree[r][p] is the bulb in row r, position p. Every bulb starts off ('K').
var tree = new char[size][];
for (var r = 0; r < size; r++)
{
    tree[r] = new string('K', r + 1).ToCharArray();
}

foreach (var line in lines.Skip(1))
{
    var words = Words(line);
    if (words[0] == "SET")
    {
        // Start here. "SET r p C" paints bulb (r, p) with colour C.
    }
    // Add the other instructions as the puzzles need them.
    // REPEAT and END need more than this loop: see "What your program reads" in docs/spec.md.
}

// Print anything you like while you debug: hth shows it to you.
// hth takes the LAST line you print as your answer, so keep this WriteLine last.
Console.WriteLine(string.Concat(tree.Select(row => new string(row))));
return 0;

static string[] Words(string line) => line.Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries);

static int StopWithHint()
{
    Console.Error.WriteLine(Hint);
    return 1;
}
