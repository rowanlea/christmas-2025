package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"hth/internal/api"
)

const usage = `usage:
  hth login <team>                 create a new team
  hth login <team> --secret S      join your partner's team
  hth run <puzzle> -- <command…>
  hth test <dir> -- <command…>
  hth show <file> -- <command…>
  hth --version
  hth --help
`

// help is printed by hth --help; usage is printed alongside errors.
var help = usage + `
Commands:
  login   One person in a pair creates the team, with no --secret:
            hth login <team>
          The server makes up the team's secret and hth prints it, with
          the line your partner should run. Your partner then joins with
          that secret:
            hth login <team> --secret S
          Don't make up a secret yourself: --secret only joins a team that
          already exists. Your team, secret and server are saved in
          hth-config.json beside hth.
  run     Fetch a challenge, pipe it to your program, submit the answer
          and print the score. The answer is the last line your program
          prints. Anything it prints before that is shown to you.
  test    Run your program on the worked examples in <dir> without
          submitting, and compare with the expected answers.
  show    Upload a light show (unlocked by full marks on Secret Santa).

Server:
  hth login uses ` + api.DefaultServer + ` unless you pass
  --server URL. run, test and show use the server from your last login.

Output:
  GIFs and viewer pages are saved to the outputs folder beside the hth
  binary, and each viewer page opens in your browser.
`

const loginUsage = `usage:
  hth login <team>                 create a new team
  hth login <team> --secret S      join your partner's team
Add --server URL to either to use a server other than the event server.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "--version", "version":
		fmt.Fprintln(stdout, buildVersionLine())
		return 0
	case "--help", "-h", "help":
		fmt.Fprint(stdout, help)
		return 0
	case "login":
		return login(args[1:], stdout, stderr)
	case "test":
		return testCmd(args[1:], stdout, stderr)
	case "run":
		return runCmd(args[1:], stdout, stderr)
	case "show":
		if _, _, ok := splitProgram(args[1:]); !ok {
			fmt.Fprintf(stderr, "hth %s: separate the program command with --\n%s", args[0], usage)
			return 2
		}
		return showCmd(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "hth: unknown command %q\n%s", args[0], usage)
		return 2
	}
}

// splitProgram splits arguments at the first "--" into hth's own arguments
// and the program command.
func splitProgram(args []string) (own, program []string, ok bool) {
	for i, a := range args {
		if a == "--" {
			return args[:i], args[i+1:], true
		}
	}
	return args, nil, false
}

func login(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, loginUsage)
		fs.PrintDefaults()
	}
	secret := fs.String("secret", "", "only to join your partner's team: the secret hth printed when they created it. Leave it out to create a new team")
	server := fs.String("server", api.DefaultServer, "server URL, used by later commands until the next login")
	var teams []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		args = fs.Args()
		if len(args) > 0 {
			teams = append(teams, args[0])
			args = args[1:]
		}
	}
	if len(teams) != 1 {
		fmt.Fprintf(stderr, "hth login: expected one team name\n%s", usage)
		return 2
	}
	team := teams[0]

	cfg, err := api.LoadConfig()
	if errors.Is(err, api.ErrCorruptConfig) {
		fmt.Fprintf(stderr, "hth login: replacing unreadable config: %v\n", err)
		cfg, err = api.Config{Server: api.DefaultServer}, nil
	}
	if err != nil {
		fmt.Fprintf(stderr, "hth login: %v\n", err)
		return 1
	}
	cfg.Server = *server
	cfg.Team = team
	if *secret != "" {
		cfg.Secret = *secret
	} else {
		s, err := api.NewClient(cfg).Register(team)
		if err != nil {
			fmt.Fprintf(stderr, "hth login: %v\n", err)
			return 1
		}
		cfg.Secret = s
	}
	if err := api.SaveConfig(cfg); err != nil {
		fmt.Fprintf(stderr, "hth login: %v\n", err)
		return 1
	}
	if *secret == "" {
		fmt.Fprintf(stdout, "Logged in as %s. Secret: %s\n", team, cfg.Secret)
		fmt.Fprintf(stdout, "Share this secret with your pair: hth login %s --secret %s\n", team, cfg.Secret)
	} else {
		fmt.Fprintf(stdout, "Logged in as %s.\n", team)
	}
	return 0
}
