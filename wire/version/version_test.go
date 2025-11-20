package version

import "testing"

func TestVersion_String(t *testing.T) {
	tests := []struct {
		name     string
		version  Version
		expected string
	}{
		{
			name:     "basic version",
			version:  NewVersion(1, 2, 3),
			expected: "1.2.3",
		},
		{
			name:     "version with zeros",
			version:  NewVersion(1, 0, 0),
			expected: "1.0.0",
		},
		{
			name:     "large version numbers",
			version:  NewVersion(10, 20, 30),
			expected: "10.20.30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.String()
			if result != tt.expected {
				t.Errorf("Version.String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestVersion_CompatibleWith(t *testing.T) {
	tests := []struct {
		name     string
		version1 Version
		version2 Version
		expected bool
	}{
		{
			name:     "same major version - compatible",
			version1: NewVersion(1, 2, 3),
			version2: NewVersion(1, 5, 0),
			expected: true,
		},
		{
			name:     "different major version - incompatible",
			version1: NewVersion(1, 2, 3),
			version2: NewVersion(2, 0, 0),
			expected: false,
		},
		{
			name:     "identical versions - compatible",
			version1: NewVersion(1, 2, 3),
			version2: NewVersion(1, 2, 3),
			expected: true,
		},
		{
			name:     "major version 0 vs 1 - incompatible",
			version1: NewVersion(0, 9, 9),
			version2: NewVersion(1, 0, 0),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version1.CompatibleWith(tt.version2)
			if result != tt.expected {
				t.Errorf("Version.CompatibleWith() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestNewVersion(t *testing.T) {
	v := NewVersion(1, 2, 3)
	if v.Major != 1 {
		t.Errorf("NewVersion().Major = %v, want 1", v.Major)
	}
	if v.Minor != 2 {
		t.Errorf("NewVersion().Minor = %v, want 2", v.Minor)
	}
	if v.Build != 3 {
		t.Errorf("NewVersion().Build = %v, want 3", v.Build)
	}
}
