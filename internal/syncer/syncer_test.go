package syncer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jarn"
)

func TestStampSkillVersionIdempotent(t *testing.T) {
	in := []byte("---\nname: jarn-spec\ndescription: \"[jarn 2.3.0] Write scoped specs\"\n---\n")
	out := string(StampSkillVersion(in, "2.4.0"))
	want := `description: "[jarn 2.4.0] Write scoped specs"`
	if !strings.Contains(out, want) {
		t.Fatalf("got %q, want substring %q", out, want)
	}
}

func TestInitAndCleanLocal(t *testing.T) {
	proj := t.TempDir()
	created, _, err := InitProject(jarn.Assets, proj, "fast", "2.4.0")
	if err != nil {
		t.Fatalf("InitProject failed: %v", err)
	}
	if len(created) == 0 {
		t.Fatalf("expected seeded files")
	}
	agents, err := os.ReadFile(filepath.Join(proj, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(agents), "Profile**: `fast`") {
		t.Fatalf("expected fast profile in AGENTS.md")
	}
	if !strings.Contains(string(agents), `jarn: "^2.4.0"`) {
		t.Fatalf("expected ^2.4.0 in AGENTS.md")
	}

	custom := filepath.Join(proj, ".agents", "rules", "custom.md")
	jarnFile := filepath.Join(proj, ".agents", "rules", "jarn-core.md")
	if err := os.MkdirAll(filepath.Dir(custom), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(custom, []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jarnFile, []byte("remove\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := CleanLocal(proj); err != nil {
		t.Fatalf("CleanLocal failed: %v", err)
	}
	if _, err := os.Stat(jarnFile); !os.IsNotExist(err) {
		t.Fatalf("expected jarn-core.md removed")
	}
	if _, err := os.Stat(custom); err != nil {
		t.Fatalf("expected custom.md preserved")
	}
}
