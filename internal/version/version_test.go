package version

import "testing"

func TestParseAndCompare(t *testing.T) {
	v1, err := Parse("v2.4.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	v2, err := Parse("2.3.2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v1.Compare(v2) <= 0 {
		t.Fatalf("expected %s > %s", v1.Raw, v2.Raw)
	}
	for _, bad := range []string{"", "2.4", "a.b.c", "-1.0.0"} {
		if _, err := Parse(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestSatisfies(t *testing.T) {
	cases := []struct {
		installed  string
		constraint string
		want       bool
	}{
		{"2.4.0", "^2.4.0", true},
		{"2.5.1", "^2.4.0", true},
		{"2.3.2", "^2.4.0", false},
		{"3.0.0", "^2.4.0", false},
		{"2.4.5", "~2.4.0", true},
		{"2.5.0", "~2.4.0", false},
		{"2.4.0", ">=2.3.2", true},
		{"2.3.1", ">=2.3.2", false},
		{"2.4.0", "2.4.0", true},
		{"2.4.1", "2.4.0", false},
		{"0.3.2", "^0.3.1", true},
		{"0.4.0", "^0.3.1", false},
	}
	for _, tc := range cases {
		got, err := Satisfies(tc.installed, tc.constraint)
		if err != nil {
			t.Fatalf("Satisfies(%q, %q) error: %v", tc.installed, tc.constraint, err)
		}
		if got != tc.want {
			t.Fatalf("Satisfies(%q, %q) = %v, want %v", tc.installed, tc.constraint, got, tc.want)
		}
	}
}
