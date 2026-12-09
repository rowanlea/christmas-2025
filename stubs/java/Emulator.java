import java.io.Console;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

public class Emulator {
    static final String HINT =
            "No puzzle to read. Start this program through hth, which sends it a puzzle:\n"
            + "  ./hth test examples -- <the command you just typed>\n"
            + "On Windows, type .\\hth.exe instead of ./hth.";

    public static void main(String[] args) throws IOException {
        // Started on its own, this program would wait for you to type a puzzle. Say so and stop.
        if (startedWithoutHth()) stopWithHint();

        // The puzzle script, without blank lines and comments.
        String input = new String(System.in.readAllBytes(), StandardCharsets.UTF_8);
        List<String> lines = new ArrayList<>();
        for (String raw : input.split("\n")) {
            String line = raw.trim();
            if (!line.isEmpty() && !line.startsWith("#")) lines.add(line);
        }
        if (lines.isEmpty()) stopWithHint();

        // The first line is "SIZE n": the number of rows.
        int size = Integer.parseInt(lines.get(0).split("\\s+")[1]);

        // The tree. tree[r][p] is the bulb in row r, position p. Every bulb starts off ('K').
        char[][] tree = new char[size][];
        for (int r = 0; r < size; r++) {
            tree[r] = "K".repeat(r + 1).toCharArray();
        }

        for (String line : lines.subList(1, lines.size())) {
            String[] words = line.split("\\s+");
            if (words[0].equals("SET")) {
                // Start here. "SET r p C" paints bulb (r, p) with colour C.
            }
            // Add the other instructions as the puzzles need them.
            // REPEAT and END need more than this loop: see "What your program reads" in docs/spec.md.
        }

        // Print anything you like while you debug: hth shows it to you.
        // hth takes the LAST line you print as your answer, so keep this println last.
        StringBuilder answer = new StringBuilder();
        for (char[] row : tree) answer.append(row);
        System.out.println(answer);
    }

    static void stopWithHint() {
        System.err.println(HINT);
        System.exit(1);
    }

    // You can ignore this. It asks whether a person, not hth, is at the keyboard.
    // Java 22 and later need Console.isTerminal; older versions do not have it.
    static boolean startedWithoutHth() {
        Console console = System.console();
        if (console == null) return false;
        try {
            return (Boolean) Console.class.getMethod("isTerminal").invoke(console);
        } catch (ReflectiveOperationException e) {
            return true;
        }
    }
}
