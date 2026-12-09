# Hack the Halls: LSCC Christmas kata

Nov 19, 2026 · @Edward Farrow

## What you're building

A kata is a short coding exercise you practise on. In this one, you and your partner write an **emulator** for a Christmas lights controller. That's a program that reads a list of instructions for the lights and works out the colour of every bulb at the end.

The tree is a triangle of 136 bulbs. Each bulb is red, green, blue, white or off. The controller has eleven instructions, and you get all of them from the start. The hard part is the puzzles: they combine the instructions in scripts far too long to work out by hand, so only working code gets through.

The `hth` tool fetches each puzzle, runs your program on it and submits your answer. Every bulb you get right counts, so a nearly-right emulator still scores. Any language works, and AI tools are allowed.

## The evening

| Time | |
| --- | --- |
| 18:30 | Food and arrivals |
| 18:50 | Ten-minute intro: the tree, the harness and the worked example |
| 19:00 | Pairs form, and puzzle 1.1 opens |
| 20:45 | The host hides the standings on the big screen |
| 20:50 | The intended approach, then two or three pairs show their designs and a few light shows play |
| 21:15 | Prizes |
| 21:30 | Pub |

The evening runs at the Codurance office, with everyone working in pairs. Set up `hth` and a starter program before you arrive (see the [README](../README.md)).

## The tree

The tree has 16 rows. Rows are numbered from 0 at the top, where the star is. Row `r` holds `r + 1` bulbs, so the tree has 136 in total. Within a row, positions are numbered from 0 at the left, so `p` runs from 0 to `r`. A bulb is written `(r, p)`:

```
        (0,0)
     (1,0) (1,1)
  (2,0) (2,1) (2,2)
```

Every bulb starts off. A bulb is always in one of five states:

| Letter | State |
| --- | --- |
| R | Red |
| G | Green |
| B | Blue |
| W | White |
| K | Off |

### Neighbours

You only need this for `GROW`. A bulb's neighbours are the two beside it in its row, the two above it and the two below it. Bulbs on an edge have fewer.

| Direction | Position |
| --- | --- |
| Left | (r, p − 1) |
| Right | (r, p + 1) |
| Up-left | (r − 1, p − 1) |
| Up-right | (r − 1, p) |
| Down-left | (r + 1, p) |
| Down-right | (r + 1, p + 1) |

## Input and output

You don't need to fetch puzzles, call a server or open any files. `hth` handles all of that. It starts your program, passes the puzzle script in, reads the answer your program prints, and submits it for you.

Your program only has to do two things:

1. **Read the script from standard input (stdin).** It's the same input your program would get if you typed into it at the keyboard.
2. **Print the answer to standard output (stdout).** That's where your language's normal print command goes.

Every language can do both, which is why any language works. The starter programs in `stubs/` already do this, so you can go straight to writing the emulator. If you start from scratch:

| Language | Read the whole script | Print the answer |
| --- | --- | --- |
| Python | `sys.stdin.read()` | `print(answer)` |
| JavaScript (Node) | `require("fs").readFileSync(0, "utf8")` | `console.log(answer)` |
| Java | `new String(System.in.readAllBytes(), StandardCharsets.UTF_8)` | `System.out.println(answer)` |
| C# | `Console.In.ReadToEnd()` | `Console.WriteLine(answer)` |
| Go | `io.ReadAll(os.Stdin)` | `fmt.Println(answer)` |

### What your program reads

A script looks like this:

```
SIZE 3
FILL G
SET 0 0 W
REPEAT 2
ROTATE
END
```

- The first line is `SIZE n`, the number of rows. Rounds 1 to 6 use 16 rows, and the worked example uses 3.
- Every other line holds one instruction. Words are uppercase and separated by single spaces.
- Ignore blank lines and lines starting with `#`.
- Run the instructions one at a time, top to bottom. Each one changes the tree as the one before it left it.
- `REPEAT n` starts a block and `END` closes it. The lines between run `n` times, then the script carries on after `END`. Blocks can sit inside other blocks.
- Lines are never indented, even inside blocks. Every line ends with `\n`, including the last one.

### What your program prints

Print one letter per bulb, in rows from the top, left to right within each row. On a three-row tree, the order is:

```
      1
    2   3
  4   5   6
```

That's 136 letters for a 16-row tree. In general, a tree with `n` rows has `n(n + 1)/2` bulbs. Don't put spaces or anything else between the letters.

### Rules

- Your program has **10 seconds** per run.
- Print the answer last. `hth` takes the last line your program prints as the answer. Anything you print before it is shown to you, so you can print while you debug.
- If your program exits with an error (a non-zero exit code), nothing is submitted.

## Worked example

On a three-row tree, this script gives the answer `RRGRGW`:

```
SIZE 3
FILL G
SET 0 0 W
ROW 2 R
ROTATE
```

`FILL G` turns every bulb green. `SET 0 0 W` makes the star white, and `ROW 2 R` makes the bottom row red. The tree now reads `WGGRRR`:

```
    W
   G G
  R R R
```

`ROTATE` turns the tree 120° clockwise. The star moves to the bottom-right corner, and the bottom row becomes the left edge:

```
    R
   R G
  R G W
```

Reading it row by row gives `RRGRGW`.

## Instructions

There are eleven instructions. Eight paint and move bulbs, and three are classic light patterns: `SEQUENCE`, `CHASE` and `FALL`. `SEQUENCE` and `CHASE` follow the [wiring](#wiring). `C` stands for a state letter.

| Instruction | What it does |
| --- | --- |
| `SET r p C` | Paint bulb (r, p) |
| `ROW r C` | Paint every bulb in row r |
| `FILL C` | Paint every bulb. `FILL K` clears the tree |
| `ROTATE` | Turn the tree 120° clockwise. The star's state moves to the bottom-right corner, that corner's moves to the bottom-left, and the bottom-left's moves to the star |
| `MIRROR` | Flip the tree left to right, so the state at (r, p) moves to (r, r − p) |
| `GROW C` | Every off bulb with at least one `C` neighbour becomes `C`. All bulbs change at once, based on the tree as it was before the instruction |
| `CYCLE` | Every lit bulb moves on one colour: R → G → B → W → R. Off bulbs stay off |
| `SEQUENCE C` | Switch on the first off bulb along the wiring, as `C`. Does nothing if every bulb is lit |
| `CHASE` | Every bulb's state moves one place along the wiring. The last bulb's state moves to the star |
| `FALL` | Every bulb's state drops straight down to (r + 2, p + 1). States that fall off the bottom are lost, and rows 0 and 1 switch off |
| `REPEAT n ... END` | Run the block n times. `n` is from 0 to 1,000,000,000. Blocks can sit inside other blocks |

### Examples

Each of these runs on a three-row tree, so each answer has six letters.

| Script (after `SIZE 3`) | Answer | Why |
| --- | --- | --- |
| `SET 1 0 R`, `SET 2 0 G`, `MIRROR` | `KKRKKG` | Each bulb moves to the other end of its row |
| `SET 0 0 R`, `GROW R` | `RRRKKK` | The star's two neighbours turn red. Row 2 stays off, because its bulbs had no red neighbour before the `GROW` |
| `SET 1 0 R`, `SET 2 2 W`, `CYCLE` | `KGKKKR` | Red becomes green, and white goes back round to red |
| `SEQUENCE R` four times | `RRRKKR` | The fourth bulb along the wiring is (2, 2), the right end of row 2 |
| `SET 0 0 R`, `CHASE` | `KRKKKK` | The star's state moves to the next bulb along the wiring, (1, 0) |
| `SET 2 0 R`, `CHASE` | `RKKKKK` | (2, 0) is the last bulb along the wiring, so its state moves to the star |

### Wiring

`SEQUENCE` and `CHASE` follow the wiring, which snakes down the tree from the star. Row 1 runs left to right, row 2 runs right to left, and the direction keeps swapping from there. On a four-row tree:

```
        1
      2 → 3
    6 ← 5 ← 4
  7 → 8 → 9 → 10
```

As positions, that's:

```
(0,0) (1,0) (1,1) (2,2) (2,1) (2,0) (3,0) (3,1) (3,2) (3,3)
```

The wiring is **not** the same as the answer order. It's also fixed to positions: `ROTATE` and `MIRROR` move the states around but never rewire the tree.

`FALL` moves states down two rows because, in a triangle, that is straight down. On a four-row tree with the star red, (1, 0) green and (1, 1) blue, one `FALL` gives `KKKKRKKGBK`.

## Scoring

Each puzzle is scored on the share of bulbs you get right:

| Bulbs right | Points |
| --- | --- |
| All of them | 100 |
| 80% to 99% | 40 at 80%, plus 2 for every percent above that, so 99% scores 78 |
| Under 80% | 0 |

Reaching 80% unlocks the next puzzle. Puzzles unlock one at a time, in order. Your best score on each puzzle counts.

Under 80% scores nothing because a wrong rotation or mirror can get 60% right by accident. The jump from 78 to 100 for the last few bulbs is deliberate: an exact emulator is the point.

Each go at a puzzle works like this:

1. You run `hth run <puzzle> -- <your command>`.
2. `hth` fetches a newly made script for that puzzle. You have five minutes to submit it.
3. Your program prints the answer, and `hth` submits it.
4. You get your score. Fix your code, test it against the worked example, and try again.

Every fetch is a new random script, so you can't reuse an old answer. Later scripts run to thousands of lines with loops that repeat a billion times. Nobody can work those out by hand in five minutes, so working code is the only way through.

## Rounds

There are 23 puzzles in seven rounds, numbered by round and puzzle (1.1, 1.2, and so on). Every puzzle uses the same eleven instructions.

**Tip:** you don't need every instruction working to start scoring. Round 1 only needs `SET`, `FILL`, `ROW`, `ROTATE` and `MIRROR`, and 1.1 only needs `SET`. Build each instruction as the puzzles need it.

The "Watch out for" column names the mistake each puzzle is designed to catch.

### Round 1: Lights On

Scripts of up to 100 lines. You can score these before your emulator is finished.

| Puzzle | Name | What the script does | Watch out for |
| --- | --- | --- | --- |
| 1.1 | Paint by Numbers | About 85 random `SET` lines | Printing the bulbs in the wrong order |
| 1.2 | Fill Your Boots | `FILL`, then long `ROW` lines and `SET` lines painting over it | Row lengths, and later lines painting over earlier ones |
| 1.3 | Turn of Events | About 85 `SET` lines, then one `ROTATE` | Which corner the star goes to |
| 1.4 | Looking Glass | About 85 `SET` lines, then one `MIRROR` | The mirror formula, especially on the middle bulb of rows with an odd number of bulbs |

### Round 2: Order, Order

Chains of up to 60 lines, where the order of `ROTATE` and `MIRROR` matters.

| Puzzle | Name | What the script does | Watch out for |
| --- | --- | --- | --- |
| 2.1 | Turn, Then Reflect | A pattern, then `ROTATE` and `MIRROR` | Getting both transforms right together |
| 2.2 | Second Thoughts | The same, with `MIRROR` first | Assuming the order doesn't matter. If you pass 2.1 and fail 2.2, that's why |
| 2.3 | Round in Circles | A pattern, then 30 random transforms | One wrong step anywhere in the chain |
| 2.4 | Three Sides to Every Story | `ROW 15` in a different colour after each of three rotations, with `SET` lines between | Painting a tree that has been turned, and which edge each corner belongs to |

For example:

```
SIZE 16
ROW 15 R
ROTATE
ROW 15 G
SET 3 1 W
ROTATE
ROW 15 B
MIRROR
```

### Round 3: Spreading Cheer

`GROW` and `CYCLE`, mixed with transforms.

| Puzzle | Name | What the script does | Watch out for |
| --- | --- | --- | --- |
| 3.1 | Growing Pains | A few seeds, then `GROW` up to seven times in one colour | Updating bulbs one by one, which floods a whole row in a single `GROW`. All bulbs must change at once |
| 3.2 | Turf War | Seeds in two colours, with `GROW R` and `GROW G` taking turns | Bulbs both colours could reach. They go to whichever colour grows first |
| 3.3 | Cornered | Seeds on the corners, with `GROW` and `ROTATE` mixed together | Checking neighbours at the corners and along the bottom row |
| 3.4 | Change of Heart | Seeds, then `REPEAT` over `CYCLE` and `GROW R` | The colour that grows changes every pass, and off bulbs never cycle |

For example:

```
SIZE 16
SET 0 0 R
SET 15 0 G
SET 15 15 B
REPEAT 9
CYCLE
GROW R
ROTATE
END
```

### Round 4: Light Show

The three light patterns, `SEQUENCE`, `CHASE` and `FALL`.

| Puzzle | Name | What the script does | Watch out for |
| --- | --- | --- | --- |
| 4.1 | Switched On | Seeds, then `REPEAT` blocks of `SEQUENCE`, up to 110 in all, changing colour between blocks | Following the answer order instead of the wiring |
| 4.2 | Chasing Tail | A pattern, then `CHASE` up to 200 times | The change of direction on each row, and the wrap from the last bulb back to the star |
| 4.3 | Falling Star | A pattern, then `FALL` up to four times, with `ROW` and `SET` lines repainting between | Dropping one row instead of two, and states lost off the bottom |
| 4.4 | Light Show | `CHASE` and `FALL` mixed with `ROTATE` and `MIRROR` | Moving the wiring with the states. The wiring stays fixed to positions |

For example:

```
SIZE 16
ROW 0 W
REPEAT 8
FALL
SEQUENCE G
END
ROTATE
REPEAT 40
CHASE
END
```

### Round 5: Long Haul

Scripts too long to work out by hand. Each one runs at most 200,000 instructions, so a simple emulator in any language finishes in time. No tricks needed.

| Puzzle | Name | What the script does | Watch out for |
| --- | --- | --- | --- |
| 5.1 | The Long List | 5,000 lines with no loops, using every instruction | Small mistakes that add up |
| 5.2 | Wheels Within Wheels | `REPEAT` blocks four deep, with counts up to 20 | Matching each `END` to its `REPEAT` |
| 5.3 | Nothing Doing | `REPEAT 0`, `REPEAT 1`, empty blocks, and comments and blank lines inside blocks | Reading unusual scripts correctly |

### Round 6: Silent Night

Loops that run up to 1,000,000,000 times. Running every pass one by one takes far longer than 10 seconds. To finish in time, spot when the tree starts repeating: once it gets back to a state it was in before, the passes after that repeat the same pattern, so you can work out the end without running them all. This is called cycle detection.

| Puzzle | Name | What the script does | Watch out for |
| --- | --- | --- | --- |
| 6.1 | Round the Clock | A pattern, then a billion passes of `ROTATE` and `CYCLE` | Running every pass. The tree repeats every 12 passes from the start |
| 6.2 | False Start | As 6.1, with `GROW` in the loop | Assuming the repeat starts at the first pass. `GROW` takes dozens of passes to fill the tree before the repeat begins |
| 6.3 | Deep Sleep | A 1,000-pass outer loop that paints a bulb, then runs a billion-pass inner loop of `ROTATE`, `CHASE` and `CYCLE` | Only checking for repeats in the outermost loop, and guessing the repeat length instead of detecting it. The inner loop repeats every 372 passes |

For example:

```
SIZE 16
SET 2 1 R
SET 9 4 G
REPEAT 1000000000
CYCLE
GROW R
ROTATE
END
```

### Round 7: Secret Santa

When you get it right, Secret Santa's tree shows a picture: Santa in his sleigh with a sack, pulled by a red-nosed reindeer, on a green tree with snow falling above. It opens as soon as you reach it.

| Puzzle | Name | What the script does | Watch out for |
| --- | --- | --- | --- |
| 7.1 | Secret Santa | A 48-row tree with 1,176 bulbs. The script paints a scrambled picture, then runs billion-pass loops of `ROTATE`, `MIRROR`, `CHASE` and `CYCLE` that unscramble it | Any instruction that's slightly wrong. One wrong step leaves a scramble instead of Santa |

The scene runs along the bottom 14 rows, where the tree is 35 to 48 bulbs wide. The spec only promises 16 rows for Rounds 1 to 6, and the worked example uses 3, so a team that read `SIZE` from the start has nothing to change for the bigger tree.

Every fetch changes the picture. The sleigh faces left or right, sits a few bulbs to either side, and carries a different-coloured sack. So even if you spot Santa on the big screen, you still have to run your own script to find out which version you got.

A perfect solve puts Santa on the big screen. A near miss puts up a recognisable but broken one, so the room can see how close you got.

### After Secret Santa: light shows

Get every bulb right on Secret Santa and you unlock light shows. Until then, `hth show` is refused with a message saying Santa comes first.

A light show is a script you write yourself, using the same eleven instructions on a 48-row tree (`SIZE 48`, the same size as Secret Santa). Run it through your own emulator:

```
hth show my-show.txt -- python emulator.py
```

`hth` previews the show in your browser, saves it as a GIF and uploads it to play on the big screen. Every step becomes one frame, and shows over 500 steps are refused. At 10 frames a second, a 500-step show plays for about 50 seconds.

Shows aren't scored. Submit as often as you like: only your latest show is kept.

---

## Behind the scenes

You don't need this section to play. It describes how the harness, the viewer and the scoreboard work.

### Challenge harness

The harness is a single binary, `hth`, for macOS, Windows and Linux. It runs your program as a separate process, so any language that reads stdin and writes stdout works, with nothing extra to install.

```
hth login team-07
hth run 3.2 -- python emulator.py
hth run 3.2 -- java -jar emulator.jar
hth test examples/ -- ./emulator
```

`hth run` takes a puzzle number and the command that starts your program. It fetches a script and pipes it into your program. It then checks the answer line has the right length and letters, renders it as a PNG, submits it and prints the score.

`hth test` is for testing as you go. It runs the worked example locally without submitting, compares your answer with the expected one, and shows both trees side by side in the viewer, with wrong bulbs ringed.

The starter stubs, one per language, each read the script, build a tree with every bulb off and print it. That's enough to prove the setup works before you write any real code. A stub started without `hth` prints how to start it and stops.

### Viewer

Every run shows its result as an animated tree in a viewer page. When the animation frames are ready, `hth` saves a self-contained HTML page, with its styles, script and tree art built in, to the `outputs` folder beside `hth`, and opens it in your browser. Nothing runs in the background and the page loads nothing from anywhere else, so it works as a local file. It's a browser page rather than a native window because it animates the same way on every operating system.

The bulbs sit on a drawn Christmas tree, deep green with layered branches and a trunk in a stand, on a plain dark background. The star bulb at (0, 0) is drawn as a star and takes that bulb's state. The decoration uses none of the bulb colours, so it can't be mistaken for a bulb.

The viewer's artwork is made ahead of time and built into `hth`, so nothing is drawn from scratch while you play. Trees are drawn on one of two grids: up to 16 rows on the 16-row grid, and 17 to 48 rows on the 48-row grid, where a smaller tree lights the top rows. For each grid, the build makes:

- a background image with the tree, trunk and stand on a plain dark background, drawn at the canvas size
- a table of bulb centres and sizes, in answer order

The viewer draws the background once, then draws each frame by colouring the bulbs from the table. A twinkle effect runs on top in the browser. Because the background is a fixed image, it can be finished by hand as pixel art. The scoreboard uses the same artwork, so trees look the same on a laptop and on the big screen.

A script of any other size falls back to a plain dark background, so nothing breaks if you experiment.

| Run | Animation | Also shown |
| --- | --- | --- |
| `hth run` | The tree changing through the script, then the final tree twinkling | Puzzle number and score |
| `hth test` | The same, for the worked example | The expected tree beside it, with wrong bulbs ringed |
| `hth show` | Every step of the show | Show length |

The frames come from your own emulator, so a broken emulator animates its own mistakes. `hth` picks up to 120 points spread through the script. For each one, it writes a shorter script that stops at that point, cutting any loop it's inside down to the passes so far, and runs your program on it. Each answer becomes one frame.

A billion-pass loop shows its first passes, then a caption such as "999,999,880 passes later" before the final tree.

These runs start after the answer is submitted, so they never use up your five minutes. Up to eight run at once, and the frames are put back in order for the GIF and the viewer page. A run that takes over 10 seconds is skipped.

Live puzzles never show the expected tree, because that would give the answer away.

Every run also saves its animation as a GIF in the `outputs` folder, made from the same frames the viewer plays. The PNG that gets submitted is always the still final tree, so the animation never affects your score.

### Scoreboard page

The scoreboard runs on the big screen all evening, with the standings on the left and a live feed of submissions on the right.

Each submission appears in the feed as a tile showing the team, the puzzle, the score out of the number of bulbs, and the tree. The page draws the tree from the bulb states the scorer checked, in the same style as the viewer. The newest tile slides in at the top, and the feed keeps the latest eight.

Showing other teams' trees gives nothing away, because every fetch makes a different script. A correct tree only answers that team's own puzzle.

Some submissions get a banner across the feed:

| Moment | Banner |
| --- | --- |
| The first perfect score on a puzzle | The team and puzzle, with the tree shown large for a few seconds |
| The first team to finish a round | The team and round |
| Any Secret Santa solve | The team, with its tree shown large |

The page updates live, through server-sent events or by checking every few seconds.

The scoreboard also has a challenge ladder. It lists every level, with 1.1 at the bottom, 7.1 near the top and "Found Santa" above it. Each team's name appears once, beside the first level where it hasn't yet reached 80%, with a bar showing how close it is. The server works out the ladder, so the page only draws it.

Light shows get their own panel under the feed, playing each team's latest show in turn. A team's first show also gets a banner.

The host hides the standings near the end. The final standings are revealed at prize-giving.
