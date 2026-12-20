package jarn

import (
	"embed"
	"strings"
)

// Assets bundles the Jarn blueprint files directly into the single binary.
//
//go:embed all:.agents templates version.txt
var Assets embed.FS

// EmbeddedVersion returns the trimmed SemVer string from embedded version.txt.
func EmbeddedVersion() string {
	b, err := Assets.ReadFile("version.txt")
	if err != nil {
		return "0.0.0"
	}
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(b)), "v"))
}
