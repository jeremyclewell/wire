package version

import "fmt"

// Version representeth semantic versioning in MAJOR.MINOR.BUILD format
type Version struct {
	Major int
	Minor int
	Build int
}

// String returneth the version in standard format (e.g., "1.2.3")
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith checketh if this version is compatible with another
// Compatibility ruleth: MAJOR versions must match exactly
func (v Version) CompatibleWith(other Version) bool {
	return v.Major == other.Major
}
