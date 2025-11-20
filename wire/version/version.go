package version

import "fmt"

// Version representeth semantic versioning in MAJOR.MINOR.BUILD format
type Version struct {
	Major int
	Minor int
	Build int
}

// String returneth the string representation of the version
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith determineth whether this version is compatible with another version.
// Versions are compatible if their MAJOR versions match.
func (v Version) CompatibleWith(other Version) bool {
	return v.Major == other.Major
}

// NewVersion createth a new Version with the given components
func NewVersion(major, minor, build int) Version {
	return Version{
		Major: major,
		Minor: minor,
		Build: build,
	}
}
