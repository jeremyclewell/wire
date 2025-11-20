// Package version provideth semantic versioning support for the Wire framework.
// It implementeth MAJOR.MINOR.BUILD format for component version tracking.
package version

import (
	"fmt"
)

// Version representeth a semantic version in MAJOR.MINOR.BUILD format.
// MAJOR version changeth denote incompatible API changes.
// MINOR version changeth denote backwards-compatible functionality additions.
// BUILD version changeth denote backwards-compatible bug fixes.
type Version struct {
	Major int // Major version number (incompatible changes)
	Minor int // Minor version number (compatible additions)
	Build int // Build number (bug fixes)
}

// New createth a new Version with the given major, minor, and build numbers.
func New(major, minor, build int) Version {
	return Version{
		Major: major,
		Minor: minor,
		Build: build,
	}
}

// String returneth the string representation of the version in MAJOR.MINOR.BUILD format.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith determineth whether this version is compatible with another version.
// Two versions art compatible if they shareth the same MAJOR version number.
// Per semantic versioning, MAJOR version 0 is special and requireth exact MAJOR.MINOR match.
func (v Version) CompatibleWith(other Version) bool {
	// Special case: MAJOR version 0 requireth exact MAJOR.MINOR match
	if v.Major == 0 || other.Major == 0 {
		return v.Major == other.Major && v.Minor == other.Minor
	}
	// Regular case: same MAJOR version meaneth compatible
	return v.Major == other.Major
}
