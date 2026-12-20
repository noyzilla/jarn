package syncer

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var (
	stampStripRE = regexp.MustCompile(`\[jarn [^\]]+\]\s*`)
	semverLineRE = regexp.MustCompile(`(?m)^([ \t]*jarn:[ \t]*"?\^?)v?[0-9]+\.[0-9]+\.[0-9]+`)
)

// StampSkillVersion prefixes `[jarn X.Y.Z]` idempotently on the frontmatter description line.
func StampSkillVersion(content []byte, ver string) []byte {
	ver = strings.TrimPrefix(strings.TrimSpace(ver), "v")
	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "description:") {
			cleaned := stampStripRE.ReplaceAllString(line, "")
			rest := strings.TrimSpace(strings.TrimPrefix(cleaned, "description:"))
			switch {
			case strings.HasPrefix(rest, `"`):
				lines[i] = `description: "[jarn ` + ver + `] ` + strings.TrimPrefix(rest, `"`)
			case strings.HasPrefix(rest, `'`):
				lines[i] = `description: '[jarn ` + ver + `] ` + strings.TrimPrefix(rest, `'`)
			default:
				lines[i] = "description: [jarn " + ver + "] " + rest
			}
			break
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

func copyFileFromFS(srcFS fs.FS, srcPath, dstPath string, mode os.FileMode) error {
	b, err := fs.ReadFile(srcFS, srcPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dstPath, b, mode)
}

func copyTreeFromFS(srcFS fs.FS, srcRoot, dstRoot string, transform func(rel string, data []byte) []byte) error {
	return fs.WalkDir(srcFS, srcRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, srcRoot)
		rel = strings.TrimPrefix(rel, "/")
		data, err := fs.ReadFile(srcFS, p)
		if err != nil {
			return err
		}
		if transform != nil {
			data = transform(rel, data)
		}
		dst := filepath.Join(dstRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if strings.HasSuffix(rel, ".sh") {
			mode = 0o755
		}
		return os.WriteFile(dst, data, mode)
	})
}

func syncSkills(srcFS fs.FS, skillsDest, ver string) error {
	if err := os.MkdirAll(skillsDest, 0o755); err != nil {
		return err
	}
	if old, err := filepath.Glob(filepath.Join(skillsDest, "jarn-*")); err == nil {
		for _, p := range old {
			_ = os.RemoveAll(p)
		}
	}
	err := copyTreeFromFS(srcFS, ".agents/skills", skillsDest, func(rel string, data []byte) []byte {
		if strings.HasSuffix(rel, "/SKILL.md") {
			return StampSkillVersion(data, ver)
		}
		return data
	})
	if err != nil {
		return err
	}

	assetCopies := map[string][]struct{ src, dst string }{
		"jarn-spec":      {{".agents/templates/docs/spec.md", "spec.md"}},
		"jarn-decisions": {{".agents/templates/docs/adr.md", "adr.md"}},
		"jarn-consult": {
			{".agents/templates/scratch/plan.md", "plan.md"},
			{".agents/templates/scratch/task-packet.md", "task-packet.md"},
			{".agents/templates/docs/exp.md", "exp.md"},
		},
		"jarn-brainstorm": {
			{".agents/templates/docs/brainstorm.md", "brainstorm.md"},
			{".agents/templates/docs/brainstorm-round.md", "brainstorm-round.md"},
			{".agents/templates/docs/brainstorm-synthesis.md", "brainstorm-synthesis.md"},
		},
	}
	for skill, items := range assetCopies {
		skillDir := filepath.Join(skillsDest, skill)
		if _, err := os.Stat(skillDir); err != nil {
			continue
		}
		for _, it := range items {
			if _, err := fs.Stat(srcFS, it.src); err == nil {
				if err := copyFileFromFS(srcFS, it.src, filepath.Join(skillDir, "assets", it.dst), 0o644); err != nil {
					return err
				}
			}
		}
	}

	updateAssets := filepath.Join(skillsDest, "jarn-framework-update", "assets")
	if _, err := os.Stat(filepath.Join(skillsDest, "jarn-framework-update")); err == nil {
		if err := os.MkdirAll(updateAssets, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(updateAssets, "VERSION"), []byte(ver+"\n"), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// SyncGlobal installs rules, stamped skills, $HOME/.jarn/ bundle, and verifier script.
func SyncGlobal(srcFS fs.FS, homeDir, ver string, targets []string, syncRules bool) ([]string, error) {
	ver = strings.TrimPrefix(strings.TrimSpace(ver), "v")
	if len(targets) == 0 {
		for _, t := range []string{"gemini", "claude", "cursor"} {
			if _, err := os.Stat(filepath.Join(homeDir, "."+t)); err == nil {
				targets = append(targets, t)
			}
		}
		if len(targets) == 0 {
			targets = []string{"gemini"}
		}
	}

	var synced []string
	for _, t := range targets {
		switch t {
		case "gemini":
			for _, d := range []string{
				filepath.Join(homeDir, ".gemini", "config", "skills"),
				filepath.Join(homeDir, ".gemini", "skills"),
			} {
				if err := syncSkills(srcFS, d, ver); err != nil {
					return synced, err
				}
				synced = append(synced, d)
			}
			agyDir := filepath.Join(homeDir, ".gemini", "antigravity")
			if _, err := os.Stat(agyDir); err == nil {
				d := filepath.Join(agyDir, "skills")
				if err := syncSkills(srcFS, d, ver); err != nil {
					return synced, err
				}
				synced = append(synced, d)
			}
			if syncRules {
				rulesDir := filepath.Join(homeDir, ".gemini", "config", "rules")
				if err := os.MkdirAll(rulesDir, 0o755); err != nil {
					return synced, err
				}
				if old, err := filepath.Glob(filepath.Join(rulesDir, "jarn-*")); err == nil {
					for _, p := range old {
						_ = os.Remove(p)
					}
				}
				if err := copyTreeFromFS(srcFS, ".agents/rules", rulesDir, nil); err != nil {
					return synced, err
				}
				synced = append(synced, rulesDir)
			}
			bundle := filepath.Join(homeDir, ".jarn")
			if err := syncBundle(srcFS, bundle, ver); err != nil {
				return synced, err
			}
			synced = append(synced, bundle)
			if users, err := filepath.Glob(filepath.Join(homeDir, ".gemini", "users", "*")); err == nil {
				for _, udir := range users {
					if fi, statErr := os.Stat(udir); statErr == nil && fi.IsDir() {
						ubundle := filepath.Join(udir, ".jarn")
						if err := syncBundle(srcFS, ubundle, ver); err != nil {
							return synced, err
						}
						synced = append(synced, ubundle)
					}
				}
			}
		case "claude":
			d := filepath.Join(homeDir, ".claude", "skills")
			if err := syncSkills(srcFS, d, ver); err != nil {
				return synced, err
			}
			synced = append(synced, d)
		case "cursor":
			d := filepath.Join(homeDir, ".cursor", "skills")
			if err := syncSkills(srcFS, d, ver); err != nil {
				return synced, err
			}
			synced = append(synced, d)
		default:
			return synced, fmt.Errorf("unknown target %q (supported: gemini, claude, cursor)", t)
		}
	}

	if runtime.GOOS != "windows" {
		shimPath := filepath.Join(homeDir, ".local", "bin", "jarn-verify")
		if err := os.MkdirAll(filepath.Dir(shimPath), 0o755); err != nil {
			return synced, err
		}
		if _, err := fs.Stat(srcFS, ".agents/scripts/jarn-verify.sh"); err == nil {
			if err := copyFileFromFS(srcFS, ".agents/scripts/jarn-verify.sh", shimPath, 0o755); err != nil {
				return synced, err
			}
		} else {
			shim := []byte("#!/bin/sh\nexec jarn verify \"$@\"\n")
			if err := os.WriteFile(shimPath, shim, 0o755); err != nil {
				return synced, err
			}
		}
		synced = append(synced, shimPath)
	}

	return synced, nil
}

func syncBundle(srcFS fs.FS, bundleDir, ver string) error {
	for _, sub := range []string{"rules", "templates"} {
		if err := os.MkdirAll(filepath.Join(bundleDir, sub), 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(bundleDir, "VERSION"), []byte(ver+"\n"), 0o644); err != nil {
		return err
	}
	if err := copyTreeFromFS(srcFS, ".agents/rules", filepath.Join(bundleDir, "rules"), nil); err != nil {
		return err
	}
	if err := syncSkills(srcFS, filepath.Join(bundleDir, "skills"), ver); err != nil {
		return err
	}
	if err := copyTreeFromFS(srcFS, ".agents/templates", filepath.Join(bundleDir, "templates"), nil); err != nil {
		return err
	}
	if _, err := fs.Stat(srcFS, ".agents/scripts/jarn-verify.sh"); err == nil {
		return copyFileFromFS(srcFS, ".agents/scripts/jarn-verify.sh", filepath.Join(bundleDir, "scripts", "jarn-verify.sh"), 0o755)
	}
	return nil
}

// InitProject performs zero-conflict seeding of root templates/ with zero .agents/ Jarn boilerplate.
func InitProject(srcFS fs.FS, targetDir, mode, ver string) (created, preserved []string, err error) {
	if mode != "safe" && mode != "fast" {
		return nil, nil, fmt.Errorf("invalid mode %q: expected safe or fast", mode)
	}
	ver = strings.TrimPrefix(strings.TrimSpace(ver), "v")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, nil, err
	}
	err = fs.WalkDir(srcFS, "templates", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel := strings.TrimPrefix(p, "templates/")
		dst := filepath.Join(targetDir, filepath.FromSlash(rel))
		if _, statErr := os.Stat(dst); statErr == nil {
			preserved = append(preserved, rel)
			return nil
		}
		data, readErr := fs.ReadFile(srcFS, p)
		if readErr != nil {
			return readErr
		}
		if rel == "AGENTS.md" {
			if mode == "fast" {
				data = bytes.ReplaceAll(data, []byte("Profile**: `safe`"), []byte("Profile**: `fast`"))
			}
			data = semverLineRE.ReplaceAll(data, []byte("${1}"+ver))
		}
		if mkErr := os.MkdirAll(filepath.Dir(dst), 0o755); mkErr != nil {
			return mkErr
		}
		if wErr := os.WriteFile(dst, data, 0o644); wErr != nil {
			return wErr
		}
		created = append(created, rel)
		return nil
	})
	if err != nil {
		return created, preserved, err
	}
	if _, statErr := os.Stat(filepath.Join(targetDir, ".git")); os.IsNotExist(statErr) {
		if _, lookErr := exec.LookPath("git"); lookErr == nil {
			cmd := exec.Command("git", "init", "-q")
			cmd.Dir = targetDir
			_ = cmd.Run()
		}
	}
	return created, preserved, nil
}

// CleanLocal removes only Jarn-managed files inside <targetDir>/.agents/.
func CleanLocal(targetDir string) ([]string, error) {
	if _, err1 := os.Stat(filepath.Join(targetDir, "install.sh")); err1 == nil {
		if _, err2 := os.Stat(filepath.Join(targetDir, "templates", "AGENTS.md")); err2 == nil {
			return nil, fmt.Errorf("refusing to run clean on the Jarn source repository itself (%s)", targetDir)
		}
	}
	agentsDir := filepath.Join(targetDir, ".agents")
	if _, err := os.Stat(agentsDir); os.IsNotExist(err) {
		return nil, nil
	}

	var removed []string
	targets := []string{
		filepath.Join(agentsDir, "rules", "jarn"),
		filepath.Join(agentsDir, "templates"),
		filepath.Join(agentsDir, "hooks.json"),
		filepath.Join(agentsDir, "scripts", "hook-guard.sh"),
		filepath.Join(agentsDir, "scripts", "jarn-verify.sh"),
		filepath.Join(agentsDir, "scripts", "jarn-framework-update.sh"),
		filepath.Join(agentsDir, "scripts", "build-gemini-skill.sh"),
		filepath.Join(agentsDir, ".jarn-templates"),
		filepath.Join(agentsDir, ".jarn-version"),
	}
	for _, g := range []string{
		filepath.Join(agentsDir, "rules", "jarn-*"),
		filepath.Join(agentsDir, "skills", "jarn-*"),
	} {
		m, _ := filepath.Glob(g)
		targets = append(targets, m...)
	}
	for _, p := range targets {
		if _, err := os.Stat(p); err == nil {
			if err := os.RemoveAll(p); err != nil {
				return removed, err
			}
			removed = append(removed, p)
		}
	}
	for _, sub := range []string{"rules", "skills", "scripts", ""} {
		d := agentsDir
		if sub != "" {
			d = filepath.Join(agentsDir, sub)
		}
		_ = os.Remove(d) // removes only if empty
	}
	return removed, nil
}
