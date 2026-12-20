package verify

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckSizesAndLanguagePurity(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# AGENTS\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	refDir := filepath.Join(root, ".agents", "skills", "jarn-test", "references")
	if err := os.MkdirAll(refDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refDir, "leaf.md"), []byte("# English Leaf\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := Run(Options{RootDir: root, Mode: "fast", CheckSizes: true})
	if !res.OK {
		t.Fatalf("expected PASS, got %+v", res)
	}

	if err := os.WriteFile(filepath.Join(refDir, "leaf.md"), []byte("# ภาษาไทย\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resFail := Run(Options{RootDir: root, Mode: "fast", CheckSizes: true})
	if resFail.OK {
		t.Fatalf("expected FAIL for Thai text in references/")
	}
}

func TestMatchScopePattern(t *testing.T) {
	if !matchScopePattern(".agents/skills/**", ".agents/skills/jarn-brainstorm/references/a.md") {
		t.Fatalf("expected /** match")
	}
	if !matchScopePattern("src/*", "src/pkg/file.go") {
		t.Fatalf("expected shell-style * match")
	}
	if matchScopePattern("docs/specs/*", "src/main.go") {
		t.Fatalf("unexpected match")
	}
}

func TestExpPreMergeGate(t *testing.T) {
	t.Run("ignores gitkeep and DS_Store", func(t *testing.T) {
		root := t.TempDir()
		expDir := filepath.Join(root, "docs", "exp")
		if err := os.MkdirAll(expDir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{".gitkeep", ".DS_Store"} {
			if err := os.WriteFile(filepath.Join(expDir, name), []byte(""), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		res := Run(Options{RootDir: root, Mode: "safe", PreMerge: true})
		if !res.OK {
			t.Fatalf("expected PASS with only .gitkeep/.DS_Store, got %+v", res)
		}
	})

	cases := []struct {
		name string
		rel  string
	}{
		{name: "handoff markdown", rel: filepath.Join("docs", "exp", "2612-01-topic.handoff.md")},
		{name: "non-markdown script", rel: filepath.Join("docs", "exp", "repro.sh")},
		{name: "nested helper script", rel: filepath.Join("docs", "exp", "2612-01-topic", "helper.py")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			full := filepath.Join(root, tc.rel)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte("temp\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			res := Run(Options{RootDir: root, Mode: "safe", PreMerge: true})
			if res.OK {
				t.Fatalf("expected FAIL for uncrystallized %s", tc.rel)
			}
		})
	}
}

func TestSkillFrontmatterAndL0Combined(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, ".agents", "skills", "jarn-sample")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	longDesc := make([]byte, 1030)
	for i := range longDesc {
		longDesc[i] = 'a'
	}
	skillContent := "---\nname: jarn-sample\ndescription: " + string(longDesc) + "\n---\n# Sample\n"
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillContent), 0o644); err != nil {
		t.Fatal(err)
	}
	res := Run(Options{RootDir: root, Mode: "fast", CheckSizes: true})
	if res.OK {
		t.Fatalf("expected FAIL when SKILL.md description > 1024 chars")
	}
	// Combined L0 over 5000 should fail even when each file fits its per-file cap.
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: jarn-sample\ndescription: short\n---\n# Sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rulesDir := filepath.Join(root, ".agents", "rules")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	a := make([]byte, 2400)
	c := make([]byte, 2700)
	for i := range a {
		a[i] = 'x'
	}
	for i := range c {
		c[i] = 'y'
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), a, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rulesDir, "jarn-core.md"), c, 0o644); err != nil {
		t.Fatal(err)
	}
	resL0 := Run(Options{RootDir: root, Mode: "fast", CheckSizes: true})
	if resL0.OK {
		t.Fatalf("expected FAIL when AGENTS.md + jarn-core.md > 5000 chars")
	}
}
