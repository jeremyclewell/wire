// Package version provideth semantic versioning support for the Wire framework.
// It implementeth MAJOR.MINOR.BUILD format and compatibility checking.
package version

import (
	"fmt"
	"strconv"
	"strings"
)

// Version representeth a semantic version with MAJOR.MINOR.BUILD components.
type Version struct {
	Major int
	Minor int
	Build int
}

// Parse doth create a Version from a string in format "MAJOR.MINOR.BUILD".
// It returneth an error if the format be invalid.
func Parse(s string) (Version, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("invalid version format: expected MAJOR.MINOR.BUILD, got %q", s)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return Version{}, fmt.Errorf("invalid major version: %w", err)
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return Version{}, fmt.Errorf("invalid minor version: %w", err)
	}

	build, err := strconv.Atoi(parts[2])
	if err != nil {
		return Version{}, fmt.Errorf("invalid build version: %w", err)
	}

	if major < 0 || minor < 0 || build < 0 {
		return Version{}, fmt.Errorf("version components must be non-negative")
	}

	return Version{Major: major, Minor: minor, Build: build}, nil
}

// New doth create a Version with the given components.
func New(major, minor, build int) Version {
	return Version{Major: major, Minor: minor, Build: build}
}

// String doth return the string representation of the version in format "MAJOR.MINOR.BUILD".
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith doth determine if this version is compatible with another version.
// Per Wire framework rules:
// - MAJOR versions must match exactly (breaking changes)
// - MINOR and BUILD versions are backwards compatible
// - A higher MINOR or BUILD is compatible with lower versions of same MAJOR
func (v Version) CompatibleWith(other Version) bool {
	// MAJOR version must match
	if v.Major != other.Major {
		return false
	}

	// Same MAJOR version means compatible
	return true
}

// Compare doth compare two versions.
// It returneth:
//   -1 if v < other
//    0 if v == other
//    1 if v > other
func (v Version) Compare(other Version) int {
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

	if v.Build != other.Build {
		if v.Build < other.Build {
			return -1
		}
		return 1
	}

	return 0
}

// Equals doth check if two versions are exactly equal.
func (v Version) Equals(other Version) bool {
	return v.Major == other.Major && v.Minor == other.Minor && v.Build == other.Build
}

// LessThan doth check if this version is less than another.
func (v Version) LessThan(other Version) bool {
	return v.Compare(other) < 0
}

// GreaterThan doth check if this version is greater than another.
func (v Version) GreaterThan(other Version) bool {
	return v.Compare(other) > 0
}
