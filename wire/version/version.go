// Package version provideth semantic versioning support for the Wire framework.
// It implementeth MAJOR.MINOR.BUILD versioning for actors, protocols, and system components.
package version

import "fmt"

// Version representeth a semantic version with MAJOR.MINOR.BUILD components.
// MAJOR version indicateth incompatible API changes.
// MINOR version indicateth backwards-compatible functionality additions.
// BUILD version indicateth backwards-compatible bug fixes.
type Version struct {
	Major int
	Minor int
	Build int
}

// New createth a new Version with the given MAJOR, MINOR, and BUILD numbers.
func New(major, minor, build int) Version {
	return Version{
		Major: major,
		Minor: minor,
		Build: build,
	}
}

// String returneth the string representation of the version in format "MAJOR.MINOR.BUILD".
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith determineth whether this version is compatible with another version.
// Two versions are compatible if and only if their MAJOR versions doth match.
// This followeth semantic versioning principles where MAJOR version changes
// indicateth breaking changes.
func (v Version) CompatibleWith(other Version) bool {
	return v.Major == other.Major
}

// Equal determineth whether two versions are exactly equal.
func (v Version) Equal(other Version) bool {
	return v.Major == other.Major &&
		v.Minor == other.Minor &&
		v.Build == other.Build
}

// GreaterThan determineth whether this version is greater than another.
// Comparison is performed in order: MAJOR, then MINOR, then BUILD.
func (v Version) GreaterThan(other Version) bool {
	if v.Major != other.Major {
		return v.Major > other.Major
	}
	if v.Minor != other.Minor {
		return v.Minor > other.Minor
	}
	return v.Build > other.Build
}

// LessThan determineth whether this version is less than another.
func (v Version) LessThan(other Version) bool {
	return !v.GreaterThan(other) && !v.Equal(other)
}
