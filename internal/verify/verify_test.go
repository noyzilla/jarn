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
	root := t.TempDir()
	expDir := filepath.Join(root, "docs", "exp")
	if err := os.MkdirAll(expDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(expDir, "2612-01-topic.draft.md"), []byte("# draft\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res := Run(Options{RootDir: root, Mode: "safe", PreMerge: true})
	if res.OK {
		t.Fatalf("expected FAIL for uncrystallized docs/exp/*.md")
	}
}
