package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"jarn"
	"jarn/internal/doctor"
	"jarn/internal/syncer"
	"jarn/internal/updater"
	"jarn/internal/verify"
	"jarn/internal/version"
)

// Version is injected at release build time via -ldflags "-X main.Version=X.Y.Z".
var Version = "dev"

const (
	repoURL          = "https://github.com/noyzilla/jarn"
	handbookPath     = "docs/howto/workflow-multi-agent-cheatsheet.md"
	cliSpecPath      = "docs/specs/jarn-cli.md"
	preflightDocPath = "docs/howto/agents-preflight/SKILL.md"
)

func resolvedVersion() string {
	v := strings.TrimPrefix(strings.TrimSpace(Version), "v")
	if v == "" {
		return "dev"
	}
	return v
}

func printTopUsage(w io.Writer) {
	fmt.Fprintf(w, `jarn v%s - Swarm-Native AI Development Blueprint CLI

Usage:
  jarn <command> [flags]
  jarn <command> -h | jarn help <command>

Commands:
  version   Print installed jarn CLI SemVer (--json supported)
  doctor    Check global Jarn installation and validate project AGENTS.md dependencies
  update    Self-update jarn binary from GitHub Releases (SHA-256 verified) and sync bundle
  sync      Install or refresh global ~/.jarn bundle, rules, and version-stamped skills
  init      Seed clean Jarn v2 root docs into a project (zero .agents/ boilerplate)
  clean     Remove legacy repo-local .agents/ Jarn files while keeping custom files
  verify    Run branch, secret, write-scope, docs/exp pre-merge, size, and cmd gates
  help      Show top-level usage or detailed help for a specific command

Common Workflows (Human & AI):
  jarn update                                          # Upgrade jarn CLI + global bundle
  jarn doctor --check-project --json                   # Turn-1 preflight check
  jarn verify --mode safe --scope "src/**" --cmd "..." # Verify scoped edits
  jarn verify --pre-merge --check-sizes                # Pre-merge gate before main
  jarn init ./my-app --mode safe                       # Initialize a new repo

Exit Codes:
  0  Success / all verification gates passed
  1  Runtime error or one or more verification/doctor checks failed
  2  Invalid command, unknown flag, or bad arguments

Handbook & Reference:
  Repository:        %s
  Local AI Bundle:   ~/.jarn/rules/ , ~/.jarn/skills/
  Workflow Handbook: %s (in repo)
  CLI Specification: %s (in repo)
`, resolvedVersion(), repoURL, handbookPath, cliSpecPath)
}

func printCommandHelp(w io.Writer, topic string) bool {
	switch topic {
	case "version":
		fmt.Fprintf(w, `jarn version - Print installed jarn CLI Semantic Version

Usage:
  jarn version [--json]

Flags:
  --json   Output version as JSON ({"version":"X.Y.Z"})

Examples:
  jarn version
  jarn version --json

Reference:
  %s (%s)
`, repoURL, cliSpecPath)
		return true

	case "doctor":
		fmt.Fprintf(w, `jarn doctor - Inspect global Jarn surfaces and verify project AGENTS.md dependencies

Usage:
  jarn doctor [--check-project] [--project <dir>] [--json]

Flags:
  --check-project   Validate root AGENTS.md agents-dependencies.jarn SemVer range
  --project <dir>   Target project root directory when --check-project is set (default ".")
  --json            Output structured diagnostic report as JSON

Examples:
  jarn doctor
  jarn doctor --check-project --json
  jarn doctor --check-project --project ./my-app

Reference:
  Repository:      %s
  Preflight Guide: %s
  CLI Spec:        %s
`, repoURL, preflightDocPath, cliSpecPath)
		return true

	case "update":
		fmt.Fprintf(w, `jarn update - Self-update jarn binary from GitHub Releases and sync global bundle

Usage:
  jarn update [--check] [--version <vX.Y.Z>] [--targets gemini,claude,cursor] [--no-rules] [--json]

Flags:
  --check              Check latest GitHub Release vs installed version without modifying disk
  --version <vX.Y.Z>   Install a specific SemVer release tag instead of latest
  --targets <list>     Comma-separated tool homes forwarded to post-update sync
  --no-rules           Skip syncing jarn-*.md rules into ~/.gemini/config/rules
  --json               Output structured update status as JSON

Examples:
  jarn update
  jarn update --check
  jarn update --check --json
  jarn update --version v2.6.0

Reference:
  %s (%s)
`, repoURL, cliSpecPath)
		return true

	case "sync":
		fmt.Fprintf(w, `jarn sync - Synchronize embedded Jarn rules, skills, templates, and ~/.jarn bundle

Usage:
  jarn sync [--targets gemini,claude,cursor] [--no-rules] [--from-local <dir>]

Flags:
  --targets <list>     Comma-separated tool homes to sync (auto-detected when omitted)
  --no-rules           Skip syncing jarn-*.md rules into ~/.gemini/config/rules
  --from-local <dir>   Sync assets from a local Jarn repo directory instead of embedded assets

Examples:
  jarn sync
  jarn sync --targets gemini,claude
  jarn sync --from-local .

Reference:
  %s (README.md)
`, repoURL)
		return true

	case "init":
		fmt.Fprintf(w, `jarn init - Seed clean Jarn v2 starter docs into a directory (zero .agents/ boilerplate)

Usage:
  jarn init [dir] [--mode safe|fast]

Arguments:
  [dir]   Target project directory to initialize (default ".")

Flags:
  --mode <safe|fast>   Safety profile stamped into AGENTS.md (default "safe")

Examples:
  jarn init . --mode safe
  jarn init ./my-app --mode fast

Reference:
  %s (README.md, %s)
`, repoURL, handbookPath)
		return true

	case "clean":
		fmt.Fprintf(w, `jarn clean - Remove legacy vendored Jarn files from .agents/ while preserving custom files

Usage:
  jarn clean [dir]

Arguments:
  [dir]   Target project directory to clean (default "."; refuses to clean Jarn source repo)

Examples:
  jarn clean .
  jarn clean ./legacy-repo

Reference:
  %s (README.md)
`, repoURL)
		return true

	case "verify":
		fmt.Fprintf(w, `jarn verify - Run tool-agnostic branch, secret, write-scope, hygiene, size, and test gates

Usage:
  jarn verify [--mode safe|fast] [--pre-merge] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<cmd>"] [--json]

Flags:
  --mode <safe|fast>   Override safety profile (auto-detected from AGENTS.md when omitted)
  --pre-merge          Block uncrystallized files inside docs/exp/ before merging to main
  --scope <globs>      Comma-separated write_scope globs; fails if dirty git paths fall outside
  --check-sizes        Validate L0/L2 character ceilings, skill frontmatter, and English-only purity
  --cmd "<command>"    Run targeted verification command via POSIX sh (or cmd /C on Windows)
  --json               Output structured gate results as JSON

Examples:
  jarn verify --mode safe --scope "engine/lab/**,docs/specs/lab.md"
  jarn verify --pre-merge --check-sizes --cmd "go test ./..."
  jarn verify --json

Reference:
  %s (%s, %s)
`, repoURL, cliSpecPath, handbookPath)
		return true

	case "help":
		printTopUsage(w)
		return true
	}
	return false
}

func hasHelpFlag(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return true
		}
		if a == "--" {
			break
		}
	}
	return false
}

// reorderFlagsFirst allows positional arguments (such as <dir> in `jarn init ./app --mode fast`)
// to appear either before or after flags while preserving flag-value pairs.
func reorderFlagsFirst(args []string, valueFlags map[string]bool) []string {
	var flagsPart []string
	var posPart []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			posPart = append(posPart, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flagsPart = append(flagsPart, a)
			name := strings.TrimLeft(a, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && i+1 < len(args) {
				i++
				flagsPart = append(flagsPart, args[i])
			}
		} else {
			posPart = append(posPart, a)
		}
	}
	return append(flagsPart, posPart...)
}

func parseCommaList(raw string) []string {
	var out []string
	if strings.TrimSpace(raw) != "" {
		for _, t := range strings.Split(raw, ",") {
			if trimmed := strings.TrimSpace(t); trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}
	return out
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printTopUsage(os.Stderr)
		return 2
	}
	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "help", "-h", "--help":
		if len(rest) == 0 {
			printTopUsage(os.Stdout)
			return 0
		}
		if len(rest) == 1 && printCommandHelp(os.Stdout, rest[0]) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "Unknown help topic: %s\n\n", strings.Join(rest, " "))
		printTopUsage(os.Stderr)
		return 2

	case "version", "--version", "-v":
		if hasHelpFlag(rest) {
			printCommandHelp(os.Stdout, "version")
			return 0
		}
		fsFlags := flag.NewFlagSet("version", flag.ContinueOnError)
		fsFlags.SetOutput(os.Stderr)
		asJSON := fsFlags.Bool("json", false, "output JSON")
		if err := fsFlags.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				printCommandHelp(os.Stdout, "version")
				return 0
			}
			return 2
		}
		if fsFlags.NArg() > 0 {
			fmt.Fprintf(os.Stderr, "Error: unexpected arguments for version: %s\n", strings.Join(fsFlags.Args(), " "))
			return 2
		}
		ver := resolvedVersion()
		if *asJSON {
			b, _ := json.Marshal(map[string]string{"version": ver})
			fmt.Println(string(b))
		} else {
			fmt.Println(ver)
		}
		return 0

	case "doctor":
		if hasHelpFlag(rest) {
			printCommandHelp(os.Stdout, "doctor")
			return 0
		}
		fsFlags := flag.NewFlagSet("doctor", flag.ContinueOnError)
		fsFlags.SetOutput(os.Stderr)
		checkProject := fsFlags.Bool("check-project", false, "verify project AGENTS.md agents-dependencies.jarn")
		projectDir := fsFlags.String("project", ".", "project root directory")
		asJSON := fsFlags.Bool("json", false, "output JSON")
		if err := fsFlags.Parse(rest); err != nil {
			return 2
		}
		if fsFlags.NArg() > 0 {
			fmt.Fprintf(os.Stderr, "Error: unexpected arguments for doctor: %s\n", strings.Join(fsFlags.Args(), " "))
			return 2
		}
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		rep := doctor.Run(home, *projectDir, *checkProject, resolvedVersion())
		if *asJSON {
			b, _ := json.MarshalIndent(rep, "", "  ")
			fmt.Println(string(b))
		} else {
			for _, c := range rep.Checks {
				tag := "PASS"
				if !c.OK {
					tag = "FAIL"
				}
				fmt.Printf("[%s] %s: %s\n", tag, c.Name, c.Detail)
			}
		}
		if !rep.OK {
			return 1
		}
		return 0

	case "update":
		if hasHelpFlag(rest) {
			printCommandHelp(os.Stdout, "update")
			return 0
		}
		fsFlags := flag.NewFlagSet("update", flag.ContinueOnError)
		fsFlags.SetOutput(os.Stderr)
		checkOnly := fsFlags.Bool("check", false, "check latest release without modifying disk")
		targetVer := fsFlags.String("version", "", "install specific SemVer tag (e.g. v2.6.0)")
		targetsRaw := fsFlags.String("targets", "", "comma-separated targets (gemini,claude,cursor)")
		noRules := fsFlags.Bool("no-rules", false, "skip global rule sync")
		asJSON := fsFlags.Bool("json", false, "output JSON")
		if err := fsFlags.Parse(rest); err != nil {
			return 2
		}
		if fsFlags.NArg() > 0 {
			fmt.Fprintf(os.Stderr, "Error: unexpected arguments for update: %s\n", strings.Join(fsFlags.Args(), " "))
			return 2
		}
		if strings.TrimSpace(*targetVer) != "" {
			if _, err := version.Parse(*targetVer); err != nil {
				fmt.Fprintf(os.Stderr, "Error: invalid --version %q: %v\n", *targetVer, err)
				return 2
			}
		}
		res, err := updater.Run(updater.Options{
			CurrentVersion: resolvedVersion(),
			TargetVersion:  strings.TrimSpace(*targetVer),
			CheckOnly:      *checkOnly,
			Targets:        parseCommaList(*targetsRaw),
			NoRules:        *noRules,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		if *asJSON {
			b, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Println(res.Detail)
		}
		return 0

	case "sync":
		if hasHelpFlag(rest) {
			printCommandHelp(os.Stdout, "sync")
			return 0
		}
		fsFlags := flag.NewFlagSet("sync", flag.ContinueOnError)
		fsFlags.SetOutput(os.Stderr)
		targetsRaw := fsFlags.String("targets", "", "comma-separated targets (gemini,claude,cursor)")
		noRules := fsFlags.Bool("no-rules", false, "skip global rule sync")
		fromLocal := fsFlags.String("from-local", "", "sync from local directory instead of embedded bundle")
		if err := fsFlags.Parse(rest); err != nil {
			return 2
		}
		if fsFlags.NArg() > 0 {
			fmt.Fprintf(os.Stderr, "Error: unexpected arguments for sync: %s\n", strings.Join(fsFlags.Args(), " "))
			return 2
		}
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		var srcFS fs.FS = jarn.Assets
		if *fromLocal != "" {
			srcFS = os.DirFS(*fromLocal)
		}
		ver := resolvedVersion()
		synced, err := syncer.SyncGlobal(srcFS, home, ver, parseCommaList(*targetsRaw), !*noRules)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Printf("Jarn %s synced (%d paths)\n", ver, len(synced))
		return 0

	case "init":
		if hasHelpFlag(rest) {
			printCommandHelp(os.Stdout, "init")
			return 0
		}
		normalized := reorderFlagsFirst(rest, map[string]bool{"mode": true})
		fsFlags := flag.NewFlagSet("init", flag.ContinueOnError)
		fsFlags.SetOutput(os.Stderr)
		mode := fsFlags.String("mode", "safe", "safety profile (safe|fast)")
		if err := fsFlags.Parse(normalized); err != nil {
			return 2
		}
		if fsFlags.NArg() > 1 {
			fmt.Fprintf(os.Stderr, "Error: init accepts at most one target directory, got: %s\n", strings.Join(fsFlags.Args(), " "))
			return 2
		}
		if *mode != "safe" && *mode != "fast" {
			fmt.Fprintf(os.Stderr, "Error: --mode must be 'safe' or 'fast' (got %q)\n", *mode)
			return 2
		}
		dir := "."
		if fsFlags.NArg() == 1 {
			dir = fsFlags.Arg(0)
		}
		created, preserved, err := syncer.InitProject(jarn.Assets, dir, *mode, resolvedVersion())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Printf("Initialized %s (mode=%s, created=%d, preserved=%d)\n", dir, *mode, len(created), len(preserved))
		return 0

	case "clean":
		if hasHelpFlag(rest) {
			printCommandHelp(os.Stdout, "clean")
			return 0
		}
		fsFlags := flag.NewFlagSet("clean", flag.ContinueOnError)
		fsFlags.SetOutput(os.Stderr)
		if err := fsFlags.Parse(reorderFlagsFirst(rest, nil)); err != nil {
			return 2
		}
		if fsFlags.NArg() > 1 {
			fmt.Fprintf(os.Stderr, "Error: clean accepts at most one target directory, got: %s\n", strings.Join(fsFlags.Args(), " "))
			return 2
		}
		dir := "."
		if fsFlags.NArg() == 1 {
			dir = fsFlags.Arg(0)
		}
		removed, err := syncer.CleanLocal(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Printf("Cleaned %d Jarn-managed paths from %s\n", len(removed), dir)
		return 0

	case "verify":
		if hasHelpFlag(rest) {
			printCommandHelp(os.Stdout, "verify")
			return 0
		}
		fsFlags := flag.NewFlagSet("verify", flag.ContinueOnError)
		fsFlags.SetOutput(os.Stderr)
		mode := fsFlags.String("mode", "", "safety profile (safe|fast)")
		preMerge := fsFlags.Bool("pre-merge", false, "enforce docs/exp crystallization gate")
		scope := fsFlags.String("scope", "", "comma-separated write_scope globs")
		checkSizes := fsFlags.Bool("check-sizes", false, "check agent file size budgets and English-only purity")
		verifyCmd := fsFlags.String("cmd", "", "custom verify command run via POSIX sh")
		asJSON := fsFlags.Bool("json", false, "output JSON")
		if err := fsFlags.Parse(rest); err != nil {
			return 2
		}
		if fsFlags.NArg() > 0 {
			fmt.Fprintf(os.Stderr, "Error: unexpected arguments for verify: %s\n", strings.Join(fsFlags.Args(), " "))
			return 2
		}
		if *mode != "" && *mode != "safe" && *mode != "fast" {
			fmt.Fprintf(os.Stderr, "Error: --mode must be 'safe' or 'fast' (got %q)\n", *mode)
			return 2
		}
		res := verify.Run(verify.Options{
			RootDir:    ".",
			Mode:       *mode,
			PreMerge:   *preMerge,
			Scope:      *scope,
			CheckSizes: *checkSizes,
			Cmd:        *verifyCmd,
		})
		if *asJSON {
			b, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(b))
		} else {
			for _, c := range res.Checks {
				tag := "PASS"
				if !c.OK {
					tag = "FAIL"
				}
				fmt.Printf("[%s] %s: %s\n", tag, c.Name, c.Detail)
			}
			if res.OK {
				fmt.Println("JARN VERIFY: PASS")
			} else {
				fmt.Fprintln(os.Stderr, "JARN VERIFY: FAIL")
			}
		}
		if !res.OK {
			return 1
		}
		return 0

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		printTopUsage(os.Stderr)
		return 2
	}
}
