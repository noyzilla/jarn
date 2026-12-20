package doctor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDoctorCheckProject(t *testing.T) {
	home := t.TempDir()
	proj := t.TempDir()

	if err := os.MkdirAll(filepath.Join(home, ".jarn"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".jarn", "VERSION"), []byte("2.4.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".gemini", "skills", "jarn-core"), 0o755); err != nil {
		t.Fatal(err)
	}

	agents := "---\nagents-dependencies:\n  jarn: \"^2.4.0\"\n---\n# AGENTS\n"
	if err := os.WriteFile(filepath.Join(proj, "AGENTS.md"), []byte(agents), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := Run(home, proj, true, "2.4.0")
	if !rep.OK {
		t.Fatalf("expected OK report, got %+v", rep)
	}

	agentsBad := "---\nagents-dependencies:\n  jarn: \"^2.5.0\"\n---\n# AGENTS\n"
	if err := os.WriteFile(filepath.Join(proj, "AGENTS.md"), []byte(agentsBad), 0o644); err != nil {
		t.Fatal(err)
	}
	repBad := Run(home, proj, true, "2.4.0")
	if repBad.OK {
		t.Fatalf("expected failing report for ^2.5.0 vs 2.4.0, got %+v", repBad)
	}
}
