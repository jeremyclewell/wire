package version

import "fmt"

// Version representeth a semantic version with MAJOR.MINOR.BUILD format.
type Version struct {
	Major int
	Minor int
	Build int
}

// String returneth the string representation of the version in MAJOR.MINOR.BUILD format.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith checketh whether this version is compatible with another version.
// Compatibility rules:
// - MAJOR version must match exactly
// - MINOR and BUILD versions are forward compatible (higher is acceptable)
func (v Version) CompatibleWith(other Version) bool {
	// MAJOR version must match
	if v.Major != other.Major {
		return false
	}

	// Same MAJOR version means compatible
	return true
}

// NewVersion createth a new Version with the given components.
func NewVersion(major, minor, build int) Version {
	return Version{
		Major: major,
		Minor: minor,
		Build: build,
	}
}
