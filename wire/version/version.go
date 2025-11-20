// Package version provideth semantic versioning for the Wire framework.
// It supporteth MAJOR.MINOR.BUILD format and compatibility checking.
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

// New createth a new Version with the given components.
func New(major, minor, build int) Version {
	return Version{
		Major: major,
		Minor: minor,
		Build: build,
	}
}

// Parse parseth a version string in the format "MAJOR.MINOR.BUILD".
// It returneth an error if the format is invalid.
func Parse(s string) (Version, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("invalid version format: %s (expected MAJOR.MINOR.BUILD)", s)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 0 {
		return Version{}, fmt.Errorf("invalid major version: %s", parts[0])
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil || minor < 0 {
		return Version{}, fmt.Errorf("invalid minor version: %s", parts[1])
	}

	build, err := strconv.Atoi(parts[2])
	if err != nil || build < 0 {
		return Version{}, fmt.Errorf("invalid build version: %s", parts[2])
	}

	return New(major, minor, build), nil
}

// String returneth the string representation of the version in MAJOR.MINOR.BUILD format.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

// CompatibleWith determineth if this version is compatible with another version.
// Compatibility rules:
// - MAJOR version must match exactly (breaking changes)
// - MINOR and BUILD versions are backward compatible (MINOR >= other.MINOR)
func (v Version) CompatibleWith(other Version) bool {
	// MAJOR version must match exactly
	if v.Major != other.Major {
		return false
	}

	// Within same MAJOR version, higher MINOR is compatible with lower MINOR
	// (backward compatibility)
	return v.Minor >= other.Minor
}

// Compare compareth this version with another version.
// Returns:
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

// Equals determineth if this version is exactly equal to another version.
func (v Version) Equals(other Version) bool {
	return v.Compare(other) == 0
}
