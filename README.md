# Hack the Halls

Tonight you and your partner write a program that controls a Christmas tree of lights. Your program reads a list of instructions, such as "paint this bulb red" or "rotate the tree", works out the colour of every bulb at the end, and prints the result as one letter per bulb.

`hth` is the tool that connects you to the game. It fetches puzzles, runs your program on them, and sends your answer to be scored. Any language works!

The full rules are in [docs/spec.md](docs/spec.md).

## Quick start

### 1. Download hth

Download the zip for your machine from the [latest release](https://github.com/rowanlea/christmas-2025/releases/latest) and unzip it.

| Your machine | Zip |
| --- | --- |
| Mac with an M1 chip or later | `hth-macos-apple-silicon.zip` |
| Mac with an Intel chip | `hth-macos-intel.zip` |
| Windows | `hth-windows-x64.zip` |
| Linux | `hth-linux-x64.zip` (Raspberry Pi and other ARM: `hth-linux-arm64.zip`) |

Not sure which Mac you have? Apple menu > About This Mac shows the chip.

Open a terminal **in the unzipped folder** and run every command from there. On a Mac, run this once first, because the download isn't signed:

```
xattr -d com.apple.quarantine hth
```

Check it works:

```
./hth --version
```

The commands in this README start with `./hth`. **On Windows, type `.\hth.exe` instead.**

### 2. Create your team

**Only one of you creates the team.** Pick a name (1 to 24 letters, digits or hyphens) and run:

```
./hth login <team-name>
```

Don't add `--secret`. The server gives your team a secret, and `hth` prints it with a line for your partner, like this:

```
Logged in as elf-squad. Secret: 3f9a...
Share this secret with your pair: hth login elf-squad --secret 3f9a...
```

Send that line to your partner directly, not in a public channel: anyone with the secret can submit as your team.

**Your partner** joins with the same team name and that secret:

```
./hth login <team-name> --secret <secret>
```

If the name is taken, `hth login` fails with a `400`. Pick another name.

### 3. Run the starter program

The `stubs/` folder has a starter program for each language. Each one reads the instructions, builds a tree with every bulb off, and prints the tree. Run yours against the worked example:

| Language | Command |
| --- | --- |
| Python | `./hth test examples -- python3 stubs/python/emulator.py` (Windows: `python`, not `python3`) |
| JavaScript | `./hth test examples -- node stubs/javascript/emulator.js` |
| Java | `./hth test examples -- java stubs/java/Emulator.java` |
| C# | `dotnet build stubs/csharp`, then `./hth test examples -- dotnet run --no-build --project stubs/csharp` |
| Go | `./hth test examples -- go run stubs/go/main.go` |

The test **fails**, and that's expected: the starter doesn't do anything yet. If you see a result and a tree opens in your browser, your setup works.

**Always start your program through `hth`.** On its own, your program has no puzzle to read. A starter program stops with a reminder, and a program you wrote from scratch waits for input and looks stuck.

Using your own language? Everything after `--` is the command that starts your program, so any command works.

### 4. Learn the rules

Read these parts of the spec, in this order. They take about ten minutes:

1. [The tree](docs/spec.md#the-tree): how bulbs are numbered.
2. [Input and output](docs/spec.md#input-and-output): what your program reads and prints.
3. [Worked example](docs/spec.md#worked-example): a small puzzle worked through by hand.
4. [Instructions](docs/spec.md#instructions): what each instruction does.

Skip the rest for now.

### 5. Code and test

Edit your starter program, then run the same `./hth test examples -- ...` command again. Repeat until it passes. The browser page shows your tree next to the expected one, with wrong bulbs ringed.

Two rules for your program:

- Print the tree **last**. `hth` takes the last line your program prints as the answer. Anything you print before it is shown to you, so you can print while you debug.
- It must finish within 10 seconds.

### 6. Submit a puzzle

When you're ready, submit to puzzle 1.1, using the same command that starts your program:

```
./hth run 1.1 -- python3 stubs/python/emulator.py
```

`hth` fetches a fresh random puzzle, runs your program, submits the answer and prints your score. Score 80% or more to unlock the next puzzle (1.2, then 1.3 and so on). You can submit again as often as you like, and your best score counts.

**Tip:** you don't need every instruction working before you submit. Puzzle 1.1 only uses `SET`. Get that working, submit it, then add the next instruction. The [Rounds](docs/spec.md#rounds) section says which instructions each puzzle uses.

### See how you're doing

Open <https://lscc.lifeatcodurance.com/team> and sign in with your team name and secret. It shows your next puzzle and your best score on each one. Your secret is in `hth-config.json` in the unzipped folder.

## Using a coding agent

The zip includes a `hack-the-halls` skill that does steps 1 to 4 for you. Start your agent in the unzipped folder, then:

- **Claude Code:** type `/hack-the-halls`.
- **OpenAI Codex:** type `$hack-the-halls`.
- **GitHub Copilot, or any other agent:** ask it to "start Hack the Halls".

It creates or joins your team, explains the rules and sets up a starter program. After that, write your code and say "submit" whenever you want to try your current puzzle. It tells you your score and what to build next. It won't write your code unless you ask.

## Scoring

Each puzzle is scored on how many bulbs you get right:

| Bulbs right | Points |
| --- | --- |
| All of them | 100 |
| 80% to 99% | 40 to 78 (2 points for every percent above 80) |
| Under 80% | 0, and the next puzzle stays locked |

The last puzzle of each round is a gate. When you pass it, `hth` and the team page ask you to explain your solution to an organiser, who then unlocks the next round. Your score on the gate puzzle counts straight away.

## Reference

### Commands

| Command | What it does |
| --- | --- |
| `./hth login <team>` | Create a new team |
| `./hth login <team> --secret <secret>` | Join your partner's team |
| `./hth test examples -- <command>` | Run your program on the worked example. Nothing is submitted |
| `./hth run <puzzle> -- <command>` | Fetch a puzzle such as `3.2`, run your program and submit the answer |
| `./hth show <file> -- <command>` | Publish a light show (see below) |
| `./hth --version` | Show which version you have |
| `./hth --help` | Show help |

Your team, secret and server are saved in `hth-config.json` beside `hth`. Keep that file to yourself.

### Your program's answer

- The instructions arrive on stdin, one per line. Run them in order, top to bottom.
- The last line you print is your answer: one letter from `RGBWK` per bulb, row by row from the top, left to right. A tree with `n` rows has `n(n+1)/2` bulbs.
- If your program exits with an error, nothing is submitted.
- Windows line endings and trailing spaces are fine.

### Animations

After each run, `hth` saves an animated GIF and a viewer page of your tree to the `outputs` folder and opens the page in your browser. To make the animation, it runs your program again on parts of the script, so a slow program animates slowly. The animation never affects your score.

### Light shows

A perfect score on the last puzzle, Secret Santa (7.1), unlocks light shows. A show is your own script of up to 500 steps on a 48-row tree (`SIZE 48`). Publish it with `hth show`, and your latest show plays on the scoreboard. Shows aren't scored.

### Using a different server

`hth login` uses the event server, `https://lscc.lifeatcodurance.com/`. Add `--server <url>` to use another one. The other commands use the server from your last login.

### Troubleshooting

When you ask for help, include the output of `./hth --version`.

| Problem | Fix |
| --- | --- |
| `400` when creating a team | The name is invalid or taken. Pick another |
| `401` | You're not logged in, or the secret is wrong. Check you created the team without `--secret`, or ask your partner for the exact join line |
| `403` | The puzzle is locked. Score 80% on the one before it first. At the start of a round, explain your solution to an organiser |
| `409` or `410` | The puzzle was already submitted or has expired (puzzles last 5 minutes). Run the command again for a fresh one |
| "answer has N characters" or "invalid character" | The last line your program printed was not the tree. Print the tree last |
| Your program does nothing when you start it yourself | It is waiting for a puzzle. Start it through `hth` |
| Program keeps running after a timeout on Windows | Start your program directly (`node emulator.js`, not `npm start`) |
| C# problems | See [stubs/README.md](stubs/README.md) |
