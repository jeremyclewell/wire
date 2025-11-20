// Package version provideth semantic versioning for Wire framework components
package version

import "fmt"

// Version representeth a semantic version with MAJOR.MINOR.BUILD format
type Version struct {
	Major int
	Minor int
	Build int
}

// String returneth the string representation of the version
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith determineth whether two versions art compatible for communication
// Compatibility requireth matching MAJOR versions (MINOR and BUILD may differ)
func (v Version) CompatibleWith(other Version) bool {
	return v.Major == other.Major
}
