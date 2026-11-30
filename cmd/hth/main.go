package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"hth/internal/api"
)

var version = "dev"

const usage = `usage:
  hth login <team> [--secret S] [--server URL]
  hth run <puzzle> -- <command…>
  hth test <dir> -- <command…>
  hth show <file> -- <command…>
  hth --version
  hth --help
`

// help is printed by hth --help; usage is printed alongside errors.
var help = usage + `
Commands:
  login   Register a new team, or join an existing one with --secret.
          The team, secret and server are saved in your hth config.
  run     Fetch a challenge, pipe it to your program, submit the answer
          and print the score.
  test    Run your program on the worked examples in <dir> without
          submitting, and compare with the expected answers.
  show    Upload a light show (unlocked by full marks on Secret Santa).

Server:
  The default server is ` + api.DefaultServer + `.
  Use hth login <team> --server URL to use another one. The server is
  remembered for later commands and logins until you pass --server again.

Output:
  GIFs and viewer pages are saved to the outputs folder beside the hth
  binary, and each viewer page opens in your browser.
`

const loginUsage = "usage: hth login <team> [--secret S] [--server URL]\n"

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
		fmt.Fprintln(stdout, version)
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
	secret := fs.String("secret", "", "join an existing team with its secret instead of registering")
	server := fs.String("server", "", "server URL, remembered for later commands (default "+api.DefaultServer+")")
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
	if *server != "" {
		cfg.Server = *server
	}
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
