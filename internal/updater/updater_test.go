package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestAssetName(t *testing.T) {
	if got, err := AssetName("darwin", "arm64"); err != nil || got != "jarn-darwin-arm64" {
		t.Fatalf("got (%q, %v), want jarn-darwin-arm64", got, err)
	}
	if got, err := AssetName("windows", "amd64"); err != nil || got != "jarn-windows-amd64.exe" {
		t.Fatalf("got (%q, %v), want jarn-windows-amd64.exe", got, err)
	}
	if _, err := AssetName("plan9", "amd64"); err == nil {
		t.Fatalf("expected error for unsupported OS")
	}
	if _, err := AssetName("linux", "386"); err == nil {
		t.Fatalf("expected error for unsupported arch")
	}
}

func TestUpdateCheckAndSelfReplace(t *testing.T) {
	newBinBytes := []byte("#!/bin/sh\necho 2.6.0\n")
	asset := "jarn-darwin-arm64"
	checksums := fmt.Sprintf("%s  %s\n", sha256Hex(newBinBytes), asset)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/noyzilla/jarn/releases/latest":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"tag_name":"v2.6.0"}`))
		case "/noyzilla/jarn/releases/download/v2.6.0/" + asset:
			_, _ = w.Write(newBinBytes)
		case "/noyzilla/jarn/releases/download/v2.6.0/checksums.txt":
			_, _ = w.Write([]byte(checksums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".jarn"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".jarn", "VERSION"), []byte("2.5.2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	binDir := t.TempDir()
	exePath := filepath.Join(binDir, "jarn")
	if err := os.WriteFile(exePath, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Check-only mode must not overwrite the binary.
	checkRes, err := Run(Options{
		CurrentVersion:  "2.5.2",
		CheckOnly:       true,
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		ExecutablePath:  exePath,
		HomeDir:         home,
		GOOS:            "darwin",
		GOARCH:          "arm64",
	})
	if err != nil {
		t.Fatalf("check-only failed: %v", err)
	}
	if checkRes.UpToDate || checkRes.Updated || checkRes.TargetVersion != "2.6.0" {
		t.Fatalf("unexpected check-only result: %+v", checkRes)
	}
	if got, _ := os.ReadFile(exePath); string(got) != "old-binary" {
		t.Fatalf("check-only modified binary on disk")
	}

	// Full update replaces executable and triggers sync callback.
	syncCalled := false
	updRes, err := Run(Options{
		CurrentVersion:  "2.5.2",
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		ExecutablePath:  exePath,
		HomeDir:         home,
		GOOS:            "darwin",
		GOARCH:          "arm64",
		Targets:         []string{"gemini"},
		RunSync: func(gotExe string, targets []string, noRules bool) error {
			syncCalled = true
			if gotExe != exePath {
				t.Fatalf("expected exe %s, got %s", exePath, gotExe)
			}
			if len(targets) != 1 || targets[0] != "gemini" || noRules {
				t.Fatalf("unexpected sync args: targets=%v noRules=%v", targets, noRules)
			}
			return os.WriteFile(filepath.Join(home, ".jarn", "VERSION"), []byte("2.6.0\n"), 0o644)
		},
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if !syncCalled || !updRes.Updated || !updRes.Synced || !updRes.UpToDate {
		t.Fatalf("unexpected update result: %+v (syncCalled=%v)", updRes, syncCalled)
	}
	if got, _ := os.ReadFile(exePath); string(got) != string(newBinBytes) {
		t.Fatalf("binary content mismatch after update: %q", string(got))
	}

	// Running update again when already at 2.6.0 is a clean no-op.
	noopCalled := false
	noopRes, err := Run(Options{
		CurrentVersion:  "2.6.0",
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		ExecutablePath:  exePath,
		HomeDir:         home,
		GOOS:            "darwin",
		GOARCH:          "arm64",
		RunSync: func(string, []string, bool) error {
			noopCalled = true
			return nil
		},
	})
	if err != nil {
		t.Fatalf("noop update failed: %v", err)
	}
	if noopCalled || noopRes.Updated || !noopRes.UpToDate {
		t.Fatalf("expected clean no-op, got %+v (noopCalled=%v)", noopRes, noopCalled)
	}
}

func TestUpdateAbortsOnChecksumMismatchAndWindowsSwap(t *testing.T) {
	badBinBytes := []byte("tampered-binary")
	goodWinBytes := []byte("verified-windows-exe")
	winAsset := "jarn-windows-amd64.exe"

	tampered := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/noyzilla/jarn/releases/download/v2.6.0/" + winAsset:
			if tampered {
				_, _ = w.Write(badBinBytes)
			} else {
				_, _ = w.Write(goodWinBytes)
			}
		case "/noyzilla/jarn/releases/download/v2.6.0/checksums.txt":
			_, _ = w.Write([]byte(fmt.Sprintf("%s  %s\n", sha256Hex(goodWinBytes), winAsset)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	binDir := t.TempDir()
	exePath := filepath.Join(binDir, "jarn.exe")
	if err := os.WriteFile(exePath, []byte("original-exe"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := Run(Options{
		CurrentVersion:  "2.5.2",
		TargetVersion:   "v2.6.0",
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		ExecutablePath:  exePath,
		HomeDir:         t.TempDir(),
		GOOS:            "windows",
		GOARCH:          "amd64",
		RunSync:         func(string, []string, bool) error { return nil },
	})
	if err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("expected SHA-256 mismatch error, got %v", err)
	}
	if got, _ := os.ReadFile(exePath); string(got) != "original-exe" {
		t.Fatalf("existing binary must stay untouched on checksum failure")
	}

	tampered = false
	res, err := Run(Options{
		CurrentVersion:  "2.5.2",
		TargetVersion:   "2.6.0",
		APIBaseURL:      srv.URL,
		DownloadBaseURL: srv.URL,
		ExecutablePath:  exePath,
		HomeDir:         t.TempDir(),
		GOOS:            "windows",
		GOARCH:          "amd64",
		RunSync:         func(string, []string, bool) error { return nil },
	})
	if err != nil || !res.Updated {
		t.Fatalf("expected Windows swap update to succeed, got res=%+v err=%v", res, err)
	}
	if got, _ := os.ReadFile(exePath); string(got) != string(goodWinBytes) {
		t.Fatalf("expected replaced Windows binary, got %q", string(got))
	}
}
