package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersionAndHelp(t *testing.T) {
	if code := run([]string{"version"}); code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if code := run([]string{"version", "--json"}); code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	for _, helpArgs := range [][]string{
		{"help"},
		{"-h"},
		{"--help"},
		{"help", "verify"},
		{"help", "doctor"},
		{"help", "update"},
		{"help", "sync"},
		{"help", "init"},
		{"help", "clean"},
		{"help", "version"},
		{"verify", "-h"},
		{"doctor", "--help"},
		{"update", "-h"},
		{"sync", "-h"},
		{"init", "-h"},
		{"clean", "-h"},
		{"version", "-h"},
	} {
		if code := run(helpArgs); code != 0 {
			t.Fatalf("run(%v): expected 0, got %d", helpArgs, code)
		}
	}
	if code := run([]string{"help", "nonexistent"}); code != 2 {
		t.Fatalf("expected 2 for unknown help topic, got %d", code)
	}
	if code := run([]string{"unknown-cmd"}); code != 2 {
		t.Fatalf("expected 2, got %d", code)
	}
}

func TestTopUsageIncludesDescriptionsAndHandbookLinks(t *testing.T) {
	var buf bytes.Buffer
	printTopUsage(&buf)
	out := buf.String()
	for _, want := range []string{
		"Commands:",
		"update",
		"Common Workflows",
		"jarn update",
		"Exit Codes:",
		"Handbook & Reference:",
		repoURL,
		handbookPath,
		cliSpecPath,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("top usage missing %q:\n%s", want, out)
		}
	}
}

func TestInitSupportsPositionalBeforeModeFlag(t *testing.T) {
	tmp := t.TempDir()
	if code := run([]string{"init", tmp, "--mode", "fast"}); code != 0 {
		t.Fatalf("init <dir> --mode fast failed with exit %d", code)
	}
	b, err := os.ReadFile(filepath.Join(tmp, "AGENTS.md"))
	if err != nil {
		t.Fatalf("failed reading seeded AGENTS.md: %v", err)
	}
	if !strings.Contains(string(b), "`fast`") {
		t.Fatalf("expected AGENTS.md to contain fast profile, got:\n%s", string(b))
	}
}

func TestRejectInvalidModeAndUnexpectedArgs(t *testing.T) {
	if code := run([]string{"init", t.TempDir(), "--mode", "invalid"}); code != 2 {
		t.Fatalf("expected exit 2 for invalid init --mode, got %d", code)
	}
	if code := run([]string{"verify", "--mode", "invalid"}); code != 2 {
		t.Fatalf("expected exit 2 for invalid verify --mode, got %d", code)
	}
	if code := run([]string{"clean", "--unknown-flag"}); code != 2 {
		t.Fatalf("expected exit 2 for unknown clean flag, got %d", code)
	}
	if code := run([]string{"update", "--version", "not-semver"}); code != 2 {
		t.Fatalf("expected exit 2 for invalid update --version, got %d", code)
	}
	if code := run([]string{"update", "extra-arg"}); code != 2 {
		t.Fatalf("expected exit 2 for unexpected update positional arg, got %d", code)
	}
}

func TestRunUpdateCheckAgainstMockAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v2.6.0"}`))
	}))
	defer srv.Close()

	t.Setenv("JARN_API_URL", srv.URL)
	if code := run([]string{"update", "--check", "--json"}); code != 0 {
		t.Fatalf("expected exit 0 for update --check --json, got %d", code)
	}
}
