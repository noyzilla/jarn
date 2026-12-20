package main

import "testing"

func TestRunVersionAndHelp(t *testing.T) {
	if code := run([]string{"version"}); code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if code := run([]string{"version", "--json"}); code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if code := run([]string{"help"}); code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if code := run([]string{"unknown-cmd"}); code != 2 {
		t.Fatalf("expected 2, got %d", code)
	}
}
