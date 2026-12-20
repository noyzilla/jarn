package version

import (
	"fmt"
	"strconv"
	"strings"
)

// SemVer represents a strict major.minor.patch semantic version.
type SemVer struct {
	Major int
	Minor int
	Patch int
	Raw   string
}

// Parse parses a strict SemVer string ("X.Y.Z" or "vX.Y.Z", optional pre-release/build ignored for ordering).
func Parse(raw string) (SemVer, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return SemVer{}, fmt.Errorf("empty version")
	}
	core := s
	if idx := strings.IndexAny(core, "-+"); idx >= 0 {
		core = core[:idx]
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return SemVer{}, fmt.Errorf("invalid semver %q: expected major.minor.patch", raw)
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 0 {
		return SemVer{}, fmt.Errorf("invalid major version in %q", raw)
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil || minor < 0 {
		return SemVer{}, fmt.Errorf("invalid minor version in %q", raw)
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil || patch < 0 {
		return SemVer{}, fmt.Errorf("invalid patch version in %q", raw)
	}
	return SemVer{Major: major, Minor: minor, Patch: patch, Raw: s}, nil
}

// Compare returns -1 if v < other, 0 if equal, 1 if v > other.
func (v SemVer) Compare(other SemVer) int {
	if v.Major != other.Major {
		if v.Major < other.Major {
			return -1
		}
		return 1
	}
	if v.Minor != other.Minor {
		if v.Minor < other.Minor {
			return -1
		}
		return 1
	}
	if v.Patch != other.Patch {
		if v.Patch < other.Patch {
			return -1
		}
		return 1
	}
	return 0
}

// Satisfies reports whether installed satisfies constraint (^, ~, >=, or exact).
func Satisfies(installed, constraint string) (bool, error) {
	iv, err := Parse(installed)
	if err != nil {
		return false, fmt.Errorf("installed version: %w", err)
	}
	c := strings.TrimSpace(constraint)
	if c == "" {
		return false, fmt.Errorf("empty version constraint")
	}

	switch {
	case strings.HasPrefix(c, "^"):
		base, err := Parse(strings.TrimPrefix(c, "^"))
		if err != nil {
			return false, fmt.Errorf("constraint %q: %w", constraint, err)
		}
		if iv.Compare(base) < 0 {
			return false, nil
		}
		if base.Major > 0 {
			return iv.Major == base.Major, nil
		}
		if base.Minor > 0 {
			return iv.Major == 0 && iv.Minor == base.Minor, nil
		}
		return iv.Major == 0 && iv.Minor == 0 && iv.Patch == base.Patch, nil

	case strings.HasPrefix(c, "~"):
		base, err := Parse(strings.TrimPrefix(c, "~"))
		if err != nil {
			return false, fmt.Errorf("constraint %q: %w", constraint, err)
		}
		if iv.Compare(base) < 0 {
			return false, nil
		}
		return iv.Major == base.Major && iv.Minor == base.Minor, nil

	case strings.HasPrefix(c, ">="):
		base, err := Parse(strings.TrimPrefix(c, ">="))
		if err != nil {
			return false, fmt.Errorf("constraint %q: %w", constraint, err)
		}
		return iv.Compare(base) >= 0, nil

	default:
		base, err := Parse(c)
		if err != nil {
			return false, fmt.Errorf("constraint %q: %w", constraint, err)
		}
		return iv.Compare(base) == 0, nil
	}
}
