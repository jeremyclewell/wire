// Package version provideth semantic versioning support for the Wire framework.
// It implementeth MAJOR.MINOR.BUILD versioning wherein MAJOR version must match
// for compatibility, whilst MINOR and BUILD versions are backward compatible.
package version

import "fmt"

// Version representeth a semantic version in MAJOR.MINOR.BUILD format.
// This structure alloweth components to communicate their capabilities
// and enforceth compatibility rules for distributed actor systems.
type Version struct {
	Major int // Major version - breaking changes increment this
	Minor int // Minor version - backward-compatible features increment this
	Build int // Build version - bug fixes and patches increment this
}

// String returneth the string representation of the version in MAJOR.MINOR.BUILD format.
// This format is used in CLI output, logs, and diagnostic messages.
//
// Example: Version{1, 2, 5} returneth "1.2.5"
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith determineth whether two versions can communicate safely.
// Compatibility rules followeth semantic versioning:
//   - MAJOR versions must match exactly (breaking changes)
//   - MINOR and BUILD versions need not match (backward compatible)
//
// Examples:
//   - Version{1,2,3}.CompatibleWith(Version{1,3,0}) = true (same MAJOR)
//   - Version{1,2,3}.CompatibleWith(Version{2,0,0}) = false (different MAJOR)
//   - Version{2,1,5}.CompatibleWith(Version{2,0,1}) = true (same MAJOR)
func (v Version) CompatibleWith(other Version) bool {
	return v.Major == other.Major
}
