package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"jarn"
	"jarn/internal/doctor"
	"jarn/internal/syncer"
	"jarn/internal/verify"
)

// Version can be overridden at build time via -ldflags "-X main.Version=X.Y.Z".
var Version = ""

func resolvedVersion() string {
	if strings.TrimSpace(Version) != "" {
		return strings.TrimPrefix(strings.TrimSpace(Version), "v")
	}
	return jarn.EmbeddedVersion()
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: jarn <command> [flags]

Commands:
  version [--json]
  doctor  [--check-project] [--project <dir>] [--json]
  sync    [--targets gemini,claude,cursor] [--no-rules] [--from-local <dir>]
  init    <dir> [--mode safe|fast]
  clean   [dir]
  verify  [--mode safe|fast] [--pre-merge] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<cmd>"]
  help`)
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "version", "--version", "-v":
		fsFlags := flag.NewFlagSet("version", flag.ContinueOnError)
		asJSON := fsFlags.Bool("json", false, "output JSON")
		if err := fsFlags.Parse(rest); err != nil {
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
		fsFlags := flag.NewFlagSet("doctor", flag.ContinueOnError)
		checkProject := fsFlags.Bool("check-project", false, "verify project AGENTS.md agents-dependencies.jarn")
		projectDir := fsFlags.String("project", ".", "project root directory")
		asJSON := fsFlags.Bool("json", false, "output JSON")
		if err := fsFlags.Parse(rest); err != nil {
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

	case "sync":
		fsFlags := flag.NewFlagSet("sync", flag.ContinueOnError)
		targetsRaw := fsFlags.String("targets", "", "comma-separated targets (gemini,claude,cursor)")
		noRules := fsFlags.Bool("no-rules", false, "skip global rule sync")
		fromLocal := fsFlags.String("from-local", "", "sync from local directory instead of embedded bundle")
		if err := fsFlags.Parse(rest); err != nil {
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
		var targets []string
		if strings.TrimSpace(*targetsRaw) != "" {
			for _, t := range strings.Split(*targetsRaw, ",") {
				if trimmed := strings.TrimSpace(t); trimmed != "" {
					targets = append(targets, trimmed)
				}
			}
		}
		ver := resolvedVersion()
		synced, err := syncer.SyncGlobal(srcFS, home, ver, targets, !*noRules)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Printf("Jarn %s synced (%d paths)\n", ver, len(synced))
		return 0

	case "init":
		fsFlags := flag.NewFlagSet("init", flag.ContinueOnError)
		mode := fsFlags.String("mode", "safe", "safety profile (safe|fast)")
		if err := fsFlags.Parse(rest); err != nil {
			return 2
		}
		dir := "."
		if fsFlags.NArg() > 0 {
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
		dir := "."
		if len(rest) > 0 {
			dir = rest[0]
		}
		removed, err := syncer.CleanLocal(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Printf("Cleaned %d Jarn-managed paths from %s\n", len(removed), dir)
		return 0

	case "verify":
		fsFlags := flag.NewFlagSet("verify", flag.ContinueOnError)
		mode := fsFlags.String("mode", "", "safety profile (safe|fast)")
		preMerge := fsFlags.Bool("pre-merge", false, "enforce docs/exp crystallization gate")
		scope := fsFlags.String("scope", "", "comma-separated write_scope globs")
		checkSizes := fsFlags.Bool("check-sizes", false, "check agent file size budgets and English-only purity")
		verifyCmd := fsFlags.String("cmd", "", "custom verify command run via POSIX sh")
		asJSON := fsFlags.Bool("json", false, "output JSON")
		if err := fsFlags.Parse(rest); err != nil {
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

	case "help", "-h", "--help":
		usage()
		return 0

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		usage()
		return 2
	}
}
