package verify

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"unicode/utf8"
)

// Options configures a Jarn verification run.
type Options struct {
	RootDir    string
	Mode       string
	PreMerge   bool
	Scope      string
	CheckSizes bool
	Cmd        string
}

// Check captures one named verification gate outcome.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// Result aggregates all verification checks.
type Result struct {
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

var (
	secretRE       = regexp.MustCompile(`(^|/)\.env(\.[^/]+)?$|\.(pem|key|p12|pfx|keystore|kdbx)$|(^|/)(id_rsa|id_ed25519)([^/]*)$|(^|/)(credentials|service-account[^/]*)\.json$`)
	secretAllowRE  = regexp.MustCompile(`\.(example|sample|template)$|\.pub$`)
	rootPolluteRE  = regexp.MustCompile(`^(tmp|temp|scratch|repro|mock|debug)[^/]*$|\.log$`)
	fastProfileRE  = regexp.MustCompile(`((Safety )?Profile|Safety)\*\*: *` + "`fast`")
)

func (r *Result) pass(name, detail string) {
	r.Checks = append(r.Checks, Check{Name: name, OK: true, Detail: detail})
}

func (r *Result) fail(name, detail string) {
	r.OK = false
	r.Checks = append(r.Checks, Check{Name: name, OK: false, Detail: detail})
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err
}

func gitSucceeds(dir string, args ...string) bool {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	return cmd.Run() == nil
}

func extractPorcelainPaths(status string) []string {
	var paths []string
	for _, line := range strings.Split(status, "\n") {
		if len(line) < 4 {
			continue
		}
		rest := line[3:]
		if orig, dest, ok := strings.Cut(rest, " -> "); ok {
			paths = append(paths, strings.Trim(orig, `"`), strings.Trim(dest, `"`))
		} else {
			paths = append(paths, strings.Trim(rest, `"`))
		}
	}
	return paths
}

func detectMode(rootDir string) string {
	b, err := os.ReadFile(filepath.Join(rootDir, "AGENTS.md"))
	if err == nil && fastProfileRE.Match(b) {
		return "fast"
	}
	return "safe"
}

func matchScopePattern(pattern, target string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return false
	}
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return target == prefix || strings.HasPrefix(target, prefix+"/")
	}
	matched, err := filepath.Match(pattern, target)
	if err == nil && matched {
		return true
	}
	// Match shell `case` wildcard behavior where `*` spans slashes.
	var b strings.Builder
	b.WriteByte('^')
	for _, r := range pattern {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteByte('.')
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteByte('$')
	re, err := regexp.Compile(b.String())
	return err == nil && re.MatchString(target)
}

func containsThai(content []byte) bool {
	for _, r := range string(content) {
		if r >= 0x0E00 && r <= 0x0E7F {
			return true
		}
	}
	return false
}

func resPtr(r *Result) *Result { return r }

// parseFrontmatterValue extracts a single-line or quoted YAML frontmatter field value.
func parseFrontmatterValue(content []byte, key string) (string, bool) {
	text := string(content)
	if !strings.HasPrefix(text, "---\n") && !strings.HasPrefix(text, "---\r\n") {
		return "", false
	}
	lines := strings.Split(text, "\n")
	prefix := key + ":"
	for i := 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")
		if strings.TrimSpace(line) == "---" {
			break
		}
		if strings.HasPrefix(line, prefix) {
			val := strings.TrimSpace(strings.TrimPrefix(line, prefix))
			if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
				val = val[1 : len(val)-1]
			}
			return val, true
		}
	}
	return "", false
}

func checkSkillFrontmatter(res *Result, rel string, content []byte) {
	if name, ok := parseFrontmatterValue(content, "name"); ok {
		nLen := utf8.RuneCountInString(name)
		if nLen > 64 {
			res.fail("frontmatter_name:"+rel, fmt.Sprintf("%d > 64 chars", nLen))
		} else {
			res.pass("frontmatter_name:"+rel, fmt.Sprintf("%d/64 chars", nLen))
		}
	}
	if desc, ok := parseFrontmatterValue(content, "description"); ok {
		dLen := utf8.RuneCountInString(desc)
		if dLen > 1024 {
			res.fail("frontmatter_desc:"+rel, fmt.Sprintf("%d > 1024 chars", dLen))
		} else {
			res.pass("frontmatter_desc:"+rel, fmt.Sprintf("%d/1024 chars", dLen))
		}
	}
}

// Run executes all Jarn verification gates against opts.RootDir.
func Run(opts Options) Result {
	root := opts.RootDir
	if root == "" {
		root = "."
	}
	mode := opts.Mode
	if mode == "" {
		mode = detectMode(root)
	}
	res := Result{OK: true}
	branch := ""

	if gitSucceeds(root, "rev-parse", "--is-inside-work-tree") {
		branch, _ = gitOutput(root, "branch", "--show-current")
		dirty, _ := gitOutput(root, "status", "--porcelain")
		touched := extractPorcelainPaths(dirty)

		if mode == "safe" && branch == "main" && strings.TrimSpace(dirty) != "" {
			res.fail("branch_gate", "Safe mode: uncommitted edits detected directly on 'main'. Use an isolated branch or worktree.")
		} else {
			b := branch
			if b == "" {
				b = "detached"
			}
			res.pass("branch_gate", fmt.Sprintf("mode=%s, branch=%s", mode, b))
		}

		var leaks []string
		for _, p := range touched {
			if secretRE.MatchString(p) && !secretAllowRE.MatchString(p) {
				leaks = append(leaks, p)
			}
		}
		if len(leaks) > 0 {
			res.fail("secret_gate", fmt.Sprintf("Secret/key exposure risk: %s", strings.Join(leaks, " ")))
		} else {
			res.pass("secret_gate", "no .env, key, or credential files touched")
		}

		if gitSucceeds(root, "diff", "--check") && gitSucceeds(root, "diff", "--cached", "--check") {
			res.pass("diff_hygiene", "git diff --check")
		} else {
			res.fail("diff_hygiene", "whitespace errors or conflict markers")
		}

		if opts.Scope != "" && strings.TrimSpace(dirty) != "" {
			patterns := strings.Split(opts.Scope, ",")
			var outOfScope []string
			for _, f := range touched {
				ok := false
				for _, pat := range patterns {
					if matchScopePattern(pat, f) {
						ok = true
						break
					}
				}
				if !ok {
					outOfScope = append(outOfScope, f)
				}
			}
			if len(outOfScope) > 0 {
				res.fail("write_scope", fmt.Sprintf("out-of-scope edits: %s (allowed: %s)", strings.Join(outOfScope, " "), opts.Scope))
			} else {
				res.pass("write_scope", opts.Scope)
			}
		}

		var rootPollute []string
		for _, f := range touched {
			if !strings.Contains(f, "/") && rootPolluteRE.MatchString(f) {
				rootPollute = append(rootPollute, f)
			}
		}
		if len(rootPollute) > 0 {
			res.fail("root_hygiene", fmt.Sprintf("root pollution detected: %s", strings.Join(rootPollute, " ")))
		} else {
			res.pass("root_hygiene", "no scratch/log files at root")
		}
	}

	if opts.PreMerge || (mode == "safe" && branch == "main") {
		expDir := filepath.Join(root, "docs", "exp")
		if info, err := os.Stat(expDir); err == nil && info.IsDir() {
			var openExp []string
			_ = filepath.WalkDir(expDir, func(path string, d os.DirEntry, walkErr error) error {
				if walkErr != nil || d.IsDir() {
					return nil
				}
				name := d.Name()
				if name == ".gitkeep" || name == ".DS_Store" {
					return nil
				}
				rel, err := filepath.Rel(root, path)
				if err != nil {
					rel = path
				}
				openExp = append(openExp, filepath.ToSlash(rel))
				return nil
			})
			if len(openExp) > 0 {
				res.fail("exp_crystallization", fmt.Sprintf("uncrystallized docs/exp/ files: %s", strings.Join(openExp, " ")))
			} else {
				res.pass("exp_crystallization", "docs/exp/ clean for merge")
			}
		}
	}

	scratchDir := filepath.Join(root, ".scratch")
	if entries, err := os.ReadDir(scratchDir); err == nil {
		var loose []string
		for _, e := range entries {
			if !e.IsDir() && e.Name() != ".DS_Store" {
				loose = append(loose, filepath.ToSlash(filepath.Join(".scratch", e.Name())))
				continue
			}
			if e.IsDir() && e.Name() != "tmp" && e.Name() != "worktrees" {
				subDir := filepath.Join(scratchDir, e.Name())
				subEntries, _ := os.ReadDir(subDir)
				for _, se := range subEntries {
					if !se.IsDir() && se.Name() != "plan.md" && se.Name() != ".DS_Store" {
						loose = append(loose, filepath.ToSlash(filepath.Join(".scratch", e.Name(), se.Name())))
					}
				}
			}
		}
		if len(loose) > 0 {
			res.fail("scratch_hygiene", fmt.Sprintf("loose .scratch/ files: %s", strings.Join(loose, " ")))
		} else {
			res.pass("scratch_hygiene", ".scratch/ structure clean")
		}
	}

	if opts.CheckSizes {
		checkCeiling := func(rel string, limit int) {
			full := filepath.Join(root, rel)
			b, err := os.ReadFile(full)
			if err != nil {
				return
			}
			chars := utf8.RuneCount(b)
			if chars > limit {
				res.fail("size:"+rel, fmt.Sprintf("%d > %d chars", chars, limit))
			} else {
				res.pass("size:"+rel, fmt.Sprintf("%d/%d chars", chars, limit))
			}
		}
		checkCeiling("AGENTS.md", 2500)
		checkCeiling(filepath.Join("templates", "AGENTS.md"), 2500)
		checkCeiling(filepath.Join(".agents", "rules", "jarn-core.md"), 3000)

		// ADR-0012: combined L0 ceiling (AGENTS.md + jarn-core.md <= 5000 chars)
		agentsBytes, errA := os.ReadFile(filepath.Join(root, "AGENTS.md"))
		coreBytes, errC := os.ReadFile(filepath.Join(root, ".agents", "rules", "jarn-core.md"))
		if errA == nil && errC == nil {
			combined := utf8.RuneCount(agentsBytes) + utf8.RuneCount(coreBytes)
			if combined > 5000 {
				res.fail("size:L0_combined", fmt.Sprintf("%d > 5000 chars (AGENTS.md + jarn-core.md)", combined))
			} else {
				res.pass("size:L0_combined", fmt.Sprintf("%d/5000 chars (AGENTS.md + jarn-core.md)", combined))
			}
		}

		var purityFiles []string
		if rules, err := filepath.Glob(filepath.Join(root, ".agents", "rules", "jarn-*.md")); err == nil {
			for _, rf := range rules {
				rel, _ := filepath.Rel(root, rf)
				rel = filepath.ToSlash(rel)
				if rel != ".agents/rules/jarn-core.md" {
					checkCeiling(rel, 6000)
				}
				purityFiles = append(purityFiles, rf)
			}
		}
		if skills, err := filepath.Glob(filepath.Join(root, ".agents", "skills", "jarn-*", "SKILL.md")); err == nil {
			for _, sf := range skills {
				rel, _ := filepath.Rel(root, sf)
				relSlash := filepath.ToSlash(rel)
				checkCeiling(relSlash, 6000)
				if b, err := os.ReadFile(sf); err == nil {
					checkSkillFrontmatter(resPtr(&res), relSlash, b)
				}
				purityFiles = append(purityFiles, sf)
			}
		}
		if refs, err := filepath.Glob(filepath.Join(root, ".agents", "skills", "jarn-*", "references", "*.md")); err == nil {
			for _, rf := range refs {
				rel, _ := filepath.Rel(root, rf)
				checkCeiling(filepath.ToSlash(rel), 8000)
				purityFiles = append(purityFiles, rf)
			}
		}

		var nonEnglish []string
		for _, pf := range purityFiles {
			b, err := os.ReadFile(pf)
			if err == nil && containsThai(b) {
				rel, _ := filepath.Rel(root, pf)
				nonEnglish = append(nonEnglish, filepath.ToSlash(rel))
			}
		}
		if len(nonEnglish) > 0 {
			res.fail("language_purity", fmt.Sprintf("non-English (Thai) text detected: %s", strings.Join(nonEnglish, " ")))
		} else {
			res.pass("language_purity", ".agents/ English-only")
		}
	}

	if opts.Cmd != "" {
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.Command("cmd", "/C", opts.Cmd)
		} else {
			cmd = exec.Command("sh", "-c", opts.Cmd)
		}
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			res.fail("verify_cmd", fmt.Sprintf("%s failed: %v (%s)", opts.Cmd, err, strings.TrimSpace(string(out))))
		} else {
			res.pass("verify_cmd", opts.Cmd)
		}
	}

	return res
}
