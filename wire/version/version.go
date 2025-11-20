// Package version provideth semantic versioning support for the Wire framework.
package version

import "fmt"

// Version representeth a semantic version with MAJOR.MINOR.BUILD format.
// It followeth semantic versioning principles wherein MAJOR version changeth
// indicateth breaking changes, MINOR version incrementeth for new features,
// and BUILD incrementeth for bug fixes.
type Version struct {
	Major uint
	Minor uint
	Build uint
}

// New createth a new Version with the given major, minor, and build numbers.
func New(major, minor, build uint) Version {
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

// CompatibleWith checketh whether this version is compatible with another version.
// Compatibility ruleth: MAJOR versions must match exactly. MINOR and BUILD versions
// are compatible if they are greater than or equal to the required version.
func (v Version) CompatibleWith(required Version) bool {
	// MAJOR version must match exactly
	if v.Major != required.Major {
		return false
	}

	// MINOR version must be greater than or equal
	if v.Minor < required.Minor {
		return false
	}

	// If MINOR versions match, BUILD must be greater than or equal
	if v.Minor == required.Minor && v.Build < required.Build {
		return false
	}

	return true
}
