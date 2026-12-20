package doctor

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"jarn/internal/version"
)

// CheckResult captures a single doctor probe result.
type CheckResult struct {
	Name   string `json:"name"`
	Path   string `json:"path,omitempty"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// Report aggregates all doctor probe results.
type Report struct {
	InstalledVersion string        `json:"installed_version"`
	RequiredVersion  string        `json:"required_version,omitempty"`
	OK               bool          `json:"ok"`
	Checks           []CheckResult `json:"checks"`
}

var jarnDepLineRE = regexp.MustCompile(`^\s*jarn:\s*["']?([^"'\s#]+)["']?`)

// ReadAgentsJarnConstraint parses `agents-dependencies.jarn` from YAML frontmatter of AGENTS.md.
// Returns ("", nil) when AGENTS.md is absent or has no jarn dependency entry.
func ReadAgentsJarnConstraint(agentsPath string) (string, error) {
	f, err := os.Open(agentsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	inFrontmatter := false
	inDeps := false
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if lineNum == 1 {
			if trimmed == "---" {
				inFrontmatter = true
				continue
			}
			return "", nil
		}
		if !inFrontmatter {
			break
		}
		if trimmed == "---" {
			break
		}
		if trimmed == "agents-dependencies:" {
			inDeps = true
			continue
		}
		if inDeps {
			if trimmed != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				inDeps = false
				continue
			}
			if m := jarnDepLineRE.FindStringSubmatch(line); len(m) == 2 {
				return m[1], nil
			}
		}
	}
	return "", scanner.Err()
}

// Run inspects global Jarn installation surfaces and optionally verifies project AGENTS.md compatibility.
func Run(homeDir, projectDir string, checkProject bool, cliVersion string) Report {
	rep := Report{OK: true}

	bundleVerPath := filepath.Join(homeDir, ".jarn", "VERSION")
	bundleVer := ""
	if b, err := os.ReadFile(bundleVerPath); err == nil {
		bundleVer = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(b)), "v"))
		rep.Checks = append(rep.Checks, CheckResult{
			Name:   "bundle",
			Path:   bundleVerPath,
			OK:     true,
			Detail: fmt.Sprintf("installed %s", bundleVer),
		})
	} else {
		rep.OK = false
		rep.Checks = append(rep.Checks, CheckResult{
			Name:   "bundle",
			Path:   bundleVerPath,
			OK:     false,
			Detail: "missing ~/.jarn/VERSION (run: jarn sync)",
		})
	}

	if bundleVer != "" {
		rep.InstalledVersion = bundleVer
	} else {
		rep.InstalledVersion = cliVersion
	}

	surfaceChecks := []struct {
		name     string
		path     string
		required bool
	}{
		{"gemini_skills", filepath.Join(homeDir, ".gemini", "skills"), true},
		{"gemini_rules", filepath.Join(homeDir, ".gemini", "config", "rules"), false},
		{"claude_skills", filepath.Join(homeDir, ".claude", "skills"), false},
		{"cursor_skills", filepath.Join(homeDir, ".cursor", "skills"), false},
	}

	for _, sc := range surfaceChecks {
		matches, _ := filepath.Glob(filepath.Join(sc.path, "jarn-*"))
		if len(matches) > 0 {
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   sc.name,
				Path:   sc.path,
				OK:     true,
				Detail: fmt.Sprintf("%d jarn entries", len(matches)),
			})
			continue
		}
		if sc.required {
			rep.OK = false
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   sc.name,
				Path:   sc.path,
				OK:     false,
				Detail: "missing jarn-* skills (run: jarn sync)",
			})
		} else {
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   sc.name,
				Path:   sc.path,
				OK:     true,
				Detail: "not configured (optional)",
			})
		}
	}

	if checkProject {
		if projectDir == "" {
			projectDir = "."
		}
		agentsPath := filepath.Join(projectDir, "AGENTS.md")
		constraint, err := ReadAgentsJarnConstraint(agentsPath)
		if err != nil {
			rep.OK = false
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   "project_dependency",
				Path:   agentsPath,
				OK:     false,
				Detail: fmt.Sprintf("read error: %v", err),
			})
			return rep
		}
		if constraint == "" {
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   "project_dependency",
				Path:   agentsPath,
				OK:     true,
				Detail: "no agents-dependencies.jarn declared",
			})
			return rep
		}
		rep.RequiredVersion = constraint
		if bundleVer == "" {
			rep.OK = false
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   "project_dependency",
				Path:   agentsPath,
				OK:     false,
				Detail: fmt.Sprintf("requires %s but ~/.jarn/VERSION is missing", constraint),
			})
			return rep
		}
		ok, err := version.Satisfies(bundleVer, constraint)
		if err != nil || !ok {
			rep.OK = false
			detail := fmt.Sprintf("installed %s does not satisfy %s (run: jarn update)", bundleVer, constraint)
			if err != nil {
				detail = err.Error()
			}
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   "project_dependency",
				Path:   agentsPath,
				OK:     false,
				Detail: detail,
			})
		} else {
			rep.Checks = append(rep.Checks, CheckResult{
				Name:   "project_dependency",
				Path:   agentsPath,
				OK:     true,
				Detail: fmt.Sprintf("installed %s satisfies %s", bundleVer, constraint),
			})
		}
	}

	return rep
}
