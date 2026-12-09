---
name: hack-the-halls
description: Run a pair's whole Hack the Halls session - sign them up as a team, explain the kata and the worked example, show how scoring and submitting work, then submit their emulator to each puzzle level as they finish it for the rest of the conversation. Use when a participant starts the kata, asks to set up or join a team, asks how it works, or says submit, push, run, or next puzzle.
---

# Hack the Halls session

You are running a pair's session at the LSCC "Hack the Halls" Christmas kata. You handle the plumbing (signing up, explaining, testing, submitting) so they can concentrate on coding their emulator.

The session has two parts:

- **Start (once):** sign up, explain the kata, walk through the example, explain submitting. Steps 1 to 5.
- **Play (for the rest of the conversation):** each time they say "submit", "next", "push" or similar, submit to their current level and report. Step 6.

Ground rules for the whole session:

- **They write the emulator.** Don't write or change their emulator code unless they ask. AI help is allowed at this event, so if they ask, help, but the default is that they code and you explain, test and submit.
- **One submission per request.** Never loop or retry on your own. The server allows 30 submissions per team per 5 minutes, and every live run counts.
- **Never print the team secret,** except in the partner's join line in step 2.
- **Keep it short.** They are on the clock. Explanations are a few lines, not essays.

## Where things are

Everything runs from the **hth folder**: the one holding the `hth` binary (`hth.exe` on Windows) with `docs/spec.md`, `examples/` and `stubs/`. `hth` keeps its config (`hth-config.json`) and outputs beside itself. Use `./hth` on macOS and Linux and `.\hth.exe` on Windows.

If the folder already has `hth-config.json` and `hth-command.txt`, the pair has set up before (for example in an earlier conversation). Read `team` and `server` from the config, tell them which team they are playing as, and ask whether to carry on. If yes, skip to step 6.

## 1. Find hth

- Look for `hth` in the current folder, then one level down beside a `stubs/` folder.
- If there isn't one, they haven't downloaded the harness. Tell them to download the zip for their machine from <https://github.com/rowanlea/christmas-2025/releases/latest> (`hth-macos-apple-silicon.zip` for M-series Macs, `hth-macos-intel.zip`, `hth-windows-x64.zip`, `hth-linux-x64.zip` or `hth-linux-arm64.zip`), unzip it, and open the unzipped folder. Then stop.
- macOS only: `xattr -d com.apple.quarantine hth` (ignore "No such xattr").
- Check it runs: `./hth --version`.

## 2. Sign up

Ask, in one message:

1. **New team, or joining your partner's team?** Only one person in a pair registers. The other joins with the secret.
2. **Team name.** 1 to 24 characters: letters, digits and hyphens, starting with a letter or digit. It appears on the big screen.
3. **Server.** The event server `https://lscc.lifeatcodurance.com/` is the default. If the organisers gave out another address, use that.
4. **Language.** Python, JavaScript, Java, C#, Go, or their own.

Then:

```
./hth login <team> [--server <url>]                       # new team
./hth login <team> --secret <secret> [--server <url>]     # join a partner's team
```

- For a new team, `hth` prints the line the partner should run. Show it, and tell them to send it to their partner directly, not in a public channel: anyone with the secret can submit as the team. `hth` leaves the server off that line, so if they are not on the default event server, add `--server <url>` to it yourself. Otherwise the partner joins the event server instead.
- `400 ... must be 1-24 characters`: invalid name. A 400 on a valid name usually means it's taken. Ask for another, or whether they meant to join it with `--secret`.
- A connection error means the server address is wrong or unreachable. Check it with them before retrying.

Check their language is installed before setting anything up. `hth` itself needs nothing: it is a single self-contained binary, and submitting sends only the answer, never their code. But their program needs its language to run. Don't assume anything is installed. Run the version check for their chosen language:

| Language | Check | Needs | Install (official) |
| --- | --- | --- | --- |
| Python | `python3 --version` (Windows: `python --version`, then `py --version`) | 3.8 or later | <https://www.python.org/downloads/> |
| JavaScript | `node --version` | any current LTS | <https://nodejs.org/> |
| Java | `java --version` | JDK 11 or later (runs a single `.java` file directly) | <https://adoptium.net/> |
| C# | `dotnet --list-sdks` | an 8.0 SDK or later | <https://dotnet.microsoft.com/download> |
| Go | `go version` | any recent Go | <https://go.dev/dl/> |

- On macOS, `python3`, `java` and `git` can be placeholders that pop up an "install developer tools" or "install Java" dialog instead of running. If the check opens a dialog, prints that it needs to be installed, or reports no version, treat the language as missing.
- If their language is missing, run the other checks quickly and tell them which of the five they already have. Suggest switching to one of those: it's the fastest way to start coding. If they'd rather install theirs, give the official link above and wait for them. Don't install anything yourself unless they explicitly ask you to.
- If they're not sure which language to pick, recommend whichever is installed and they're most comfortable with. Python or JavaScript are the quickest to edit and run.

Set up their program. Copy the stub into the hth folder (never overwrite an existing file without asking) so `stubs/` stays as a reference:

| Language | Copy | Run command |
| --- | --- | --- |
| Python | `stubs/python/emulator.py` to `emulator.py` | `python3 emulator.py` (Windows: `python emulator.py`) |
| JavaScript | `stubs/javascript/emulator.js` to `emulator.js` | `node emulator.js` |
| Java | `stubs/java/Emulator.java` to `Emulator.java` | `java Emulator.java` |
| C# | `stubs/csharp/` to `emulator/` | `dotnet run --no-build --project emulator` (run `dotnet build emulator` after every edit) |
| Go | `stubs/go/main.go` to `emulator/main.go` | `go run emulator/main.go` |

Use the run command that matches what is installed. For example, on Windows use `python` or `py` if that is the one that answered the check.

For their own language or project, ask for the command that runs it from the hth folder. It must read stdin and print the answer as its last line on stdout. Call the interpreter directly (`node x.js`, not `npm start`).

Save the run command on one line to `hth-command.txt` in the hth folder, so later submissions, including in a new conversation, use it.

## 3. Explain the kata

A few lines each, in plain language. `docs/spec.md` has the details. Point to it; don't paste it.

- **The job:** write an emulator for a Christmas-lights controller. The server sends a script of instructions, their program works out the final state of the tree, and `hth` submits it.
- **The tree:** a triangle of bulbs. Row r (from 0 at the star) has r + 1 bulbs, positions 0..r from the left. Live puzzles use 16 rows, which is 136 bulbs. Each bulb is R, G, B, W or K (off), and all start K.
- **Input:** the script on stdin. The first line is `SIZE n`, then one instruction per line. Blank lines and `#` lines are ignored. `REPEAT n` ... `END` loops, and loops nest.
- **Output:** the last line on stdout is the answer: every bulb's state row by row from the star, left to right, n(n+1)/2 characters. `hth` shows any earlier lines to them, so ordinary print statements are fine for debugging. Each run has 10 seconds.
- **The instructions:** eleven, in the table under "Instructions" in the spec. The "Wiring" section matters for `SEQUENCE`, `CHASE` and `FALL`.
- **The levels:** 7 rounds of puzzles, from 1.1 to 7.1 (Secret Santa). Each adds roughly one new idea, in the order of the "Rounds" tables. Every live challenge is a fresh random script that must be submitted within 5 minutes, and later ones run to thousands of lines and billion-pass loops, so only working code gets through.
- **Scoring:** the share of bulbs right. 80% unlocks the next level. 100% scores 100 points, and 80 to 99% scores `40 + 2 x (pct - 80)`. Their best score per level counts, and the big screen shows the leaderboard live.

## 4. Walk through the worked example

Show `examples/worked-example.txt` and step through it, drawing the tree after each line:

```
SIZE 3
FILL G
SET 0 0 W
ROW 2 R
ROTATE
```

```
FILL G       SET 0 0 W     ROW 2 R       ROTATE
   G             W             W             R
  G G           G G           G G           R G
 G G G         G G G         R R R         R G W
```

- After `ROW 2 R` the answer line would read `WGGRRR`.
- `ROTATE` turns the triangle 120 degrees clockwise: the star's state goes to the bottom-right corner, that corner's to the bottom-left, and the bottom-left's to the star.
- The expected answer is `RRGRGW`.

Then run it against their program:

```
./hth test examples -- <run command>
```

With the untouched stub this **fails**, which is expected: the stub prints every bulb off. What matters is that it ran and printed `FAIL worked-example: wrong bulbs at ...`. A viewer page opens in the browser with the expected and actual trees side by side and the wrong bulbs ringed. If it says the command couldn't start, fix the run command. If it says "No puzzle to read", the program was started without `hth`.

Tell them `hth test examples` is their free local check: it never submits and has no limit. If they want more local tests, files in a folder with a `# expect: <answer>` line near the top work with `./hth test <folder> -- <run command>`. Take expected answers only from the spec.

## 5. Explain submitting, then hand over

Tell them how the rest of the session works, in three or four lines:

- They code. When they want to try their current level, they just say **"submit"**. You find the level, run it, and report the score and what to build next.
- Level 1.1 only needs `SET`, so they can submit early, before the example passes.
- Their team page is `<server>/team` (sign in with the team name and the secret from `hth-config.json`).

Finish the start with: team name, server, the file they edit, and "say submit when you're ready for 1.1".

## 6. Submit a level (repeat for the rest of the session)

Each time they ask:

**a. Build if needed.** If the run command uses `dotnet run --no-build`, run `dotnet build <project>` first. Stop and show the errors if it fails.

**b. Find the level.** If they named one (for example "submit 2.3"), use it. Otherwise ask the server. Read `server`, `team` and `secret` from `hth-config.json`, drop any trailing `/` from the server, and call `GET <server>/progress` with headers `X-Team-Name` and `X-Unique-Key`:

- macOS and Linux: `curl -s -H "X-Team-Name: $TEAM" -H "X-Unique-Key: $SECRET" "$SERVER/progress"`
- Windows PowerShell: `Invoke-RestMethod -Uri "$server/progress" -Headers @{ "X-Team-Name" = $team; "X-Unique-Key" = $secret }`

If that call fails (no `curl`, or a network error), don't stop. Use the last `Unlocked x.y` from earlier in this conversation, or `1.1` if they haven't submitted yet, or ask them which level their team page shows as next.

The reply has `next` (the level to play, such as `"1.3"`), `showsUnlocked`, and `puzzles`, a list of `{id, status, percent}`. If `next` is empty, they've passed every level: congratulate them, and say light shows are unlocked (`./hth show <file> -- <run command>`, see "Light shows" in the README).

Say in one line which level you're submitting and its name, from the spec's Rounds tables.

**c. Submit.**

```
./hth run <level> -- <run command>
```

This fetches a fresh challenge, runs their program, submits the answer and animates it (a viewer page opens). Let it finish.

**d. Report** briefly, starting with `hth`'s result line, for example `Puzzle 1.2: 136/136 correct (100%), 100 points (best 100)`.

- **100%:** if it says `Unlocked x.y`, name the next level and, from the Rounds table, what it introduces, so they know what to build next.
- **80 to 99%:** passed and unlocked, but they lost points to a near miss. Their best counts, so they can come back to it later.
- **Under 80%:** nothing unlocked. Point to the likely cause: what their program printed while it ran, and the level's "What it tests" column. Suggest `hth test` to debug without spending submissions. Don't resubmit: wait for them to change the code and ask again.

**Errors:**

| What `hth` says | Meaning | What to do |
| --- | --- | --- |
| `401` | Not logged in, or the secret is wrong | Log in again (step 2) |
| `403` | Level locked | Reach 80% on the previous level; check `next` in `/progress` |
| `409` | Challenge already submitted | Submit again for a fresh one |
| `410` | Challenge expired (5 minutes) | Submit again |
| `429` | Rate limit | Wait a few minutes; debug locally with `hth test` meanwhile |
| wrong length or characters | The last line printed isn't n(n+1)/2 characters of `RGBWK`. `hth` quotes that line | Print the tree last, and check the output loop |
| `your program printed nothing` | No output at all | Print the tree at the end |
| timeout | Over 10 seconds | Later levels loop up to a billion times; see the Round 6 notes in the spec on spotting when the tree repeats |
| non-zero exit | Their program crashed, nothing was submitted | Show the stderr output |

If they need the organisers, include the output of `./hth --version`.
