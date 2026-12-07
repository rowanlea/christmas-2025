# Hack the Halls

`hth` is the command-line harness for the Hack the Halls LSCC Christmas kata. It logs your team in, runs your program against puzzles, submits the answers, and renders light shows. The full kata spec is in [docs/spec.md](docs/spec.md).

## Install

Download the zip for your machine from the GitHub release and unzip it:

- `hth-macos-apple-silicon.zip`: Macs with an M1 or later chip
- `hth-macos-intel.zip`: Macs with an Intel chip
- `hth-windows-x64.zip`: Windows
- `hth-linux-x64.zip`: most Linux PCs and laptops
- `hth-linux-arm64.zip`: ARM Linux, such as a Raspberry Pi

If you're not sure which Mac you have, Apple menu > About This Mac shows the chip.

Work from the unzipped folder. It holds the `hth` binary (`hth.exe` on Windows) with `examples/`, `stubs/`, `docs/spec.md` and this README, and `hth` saves its config and output beside itself in that folder. You don't need to put `hth` on your `PATH`.

On macOS the binary is unsigned, so clear the quarantine flag once:

```
xattr -d com.apple.quarantine hth
```

Check it works from that folder with `./hth --version` (`.\hth.exe --version` on Windows). The commands below are written as `hth`; type `./hth` or `.\hth.exe` in their place.

## With a coding agent

The zip includes a `hack-the-halls` agent skill. Start your agent in the unzipped folder and start the skill:

- **Claude Code:** type `/hack-the-halls`.
- **GitHub Copilot** (VS Code agent mode or Copilot CLI): ask it to "start Hack the Halls". It picks the skill up from its description.
- **OpenAI Codex:** type `$hack-the-halls`, or pick it from `/skills`.
- **Other agents:** ask it to "start Hack the Halls". `AGENTS.md` points it to the same instructions.

It signs your team up, explains the kata and the worked example, and sets up a starter program in your language. After that, write your code and say "submit" whenever you want to try your current level: it finds the level, runs `hth run`, and tells you your score and what to build next. It submits once per request and leaves your code to you unless you ask for help.

## Commands

```
hth login <team> [--secret S] [--server URL]
hth test <dir> -- <command...>
hth run <puzzle> -- <command...>
hth show <file> -- <command...>
hth --version
hth --help
```

- `hth login <team>` registers a new team and saves its secret. To join an existing team, pass `--secret`. The team, secret and server are saved in `hth-config.json` beside the `hth` binary. Keep that file to yourself: anyone with the secret can submit as your team.
- `hth login` uses the event server, `https://lscc.lifeatcodurance.com/`, unless you pass `--server <url>`. The other commands use the server from your last login, so after trying a local server, log in again without `--server` to go back to the event server.
- `hth test examples -- <cmd>` runs your program on the worked example in `examples/` and reports whether the tree matches.
- `hth run <puzzle> -- <cmd>` fetches a live challenge for a puzzle such as `3.2`, runs your program, and submits the answer.
- `hth show <file> -- <cmd>` runs your program on a light show script and publishes the result (see Light shows).

Everything after `--` is your program's command line, for example `hth test examples -- python3 stubs/python/emulator.py`. Starter programs for Python, JavaScript, Java, C# and Go are in `stubs/`; `stubs/README.md` has the run command for each.

## Scoring and unlocks

Each puzzle is scored on the share of bulbs your render gets right. Reaching 80% unlocks the next puzzle. A perfect tree earns 100 points, 80% to 99% earns `40 + 2 x (pct - 80)` points, and anything under 80% earns 0. Your best score per puzzle counts.

## Team page

Open <https://lscc.lifeatcodurance.com/team> and sign in with your team name and secret. It shows your next puzzle, your best score on each puzzle, and how to send a light show once you unlock one. Your secret is in `hth-config.json` beside the `hth` binary.

## Your program

- The script arrives on stdin, one instruction per line. Run the instructions in order, top to bottom. [Input and output](docs/spec.md#input-and-output) in the spec has the full rules.
- Print exactly one answer line on stdout: one character from `RGBWK` per bulb, row by row from the star, left to right. A tree with `n` rows has `n(n+1)/2` bulbs.
- You have 10 seconds per run.
- stderr is shown to the team live, so print debugging there. Extra lines on stdout are rejected.
- A non-zero exit submits nothing.
- Trailing `\r`, spaces and tabs are trimmed before the answer is checked, so Windows line endings are fine.

## Animations

After a run is submitted, `hth` makes up to 120 extra runs of your program on cut-down versions of the script and turns each answer into a frame, then adds the final tree. A slow emulator therefore animates slowly, but the animation never affects your score. A frame run that fails or takes over 10 seconds is skipped. Each frame run is a separate run of your program, at most 8 at a time.

GIFs are written at 600 x 600 to an `outputs` folder beside the `hth` binary, so they stay in your copy of the repo wherever you run `hth` from:

- `hth run`: `hth-run-<puzzle>.gif`
- `hth test`: `hth-test-<example>.gif`
- `hth show`: `hth-show-<file base name>.gif`

When the animation is done, `hth` also saves a viewer page in the same folder (`hth-run-<puzzle>.html`, `hth-test.html` or `hth-show-<file base name>.html`) and opens it in your browser. The page is a single self-contained file, so it works offline and you can reopen it later. If the browser cannot be opened, you get a one-line warning and the run still counts. Live puzzles never show an expected tree.

## Light shows

A perfect score on Secret Santa (7.1) unlocks light shows. A show is a script of up to 500 steps, run with `SIZE 48`, the same grid as Secret Santa. Every step becomes one frame, and shows over 500 steps are refused. The latest show per team is kept and shown on the scoreboard. Shows are not scored.

## Troubleshooting

When you ask for help, include the output of `hth --version`. It names the release, the commit it was built from and your platform.

- **Windows and wrapper commands.** When a run times out, `hth` stops the process it started. If that process is a wrapper such as `npm` or a `.cmd` script, Windows may leave the real program running. Call the interpreter directly (`node emulator.js`, not `npm start`).
- **`403`.** The puzzle is locked. Reach 80% on the previous puzzle first. For shows, get full marks on 7.1.
- **`410`.** The challenge expired (challenges last 5 minutes). Run the command again for a fresh one.
- **`409`.** The challenge was already submitted. Run again for a fresh one.
- **`401`.** You are not logged in, or the secret is wrong. Run `hth login <team> --secret <secret>`.
