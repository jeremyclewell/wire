package version

import "testing"

func TestVersionString(t *testing.T) {
	tests := []struct {
		name     string
		version  Version
		expected string
	}{
		{
			name:     "simple version",
			version:  New(1, 2, 3),
			expected: "1.2.3",
		},
		{
			name:     "zero version",
			version:  New(0, 0, 0),
			expected: "0.0.0",
		},
		{
			name:     "large version numbers",
			version:  New(10, 20, 30),
			expected: "10.20.30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.String()
			if result != tt.expected {
				t.Errorf("Version.String() = %q, expected %q", result, tt.expected)
			}
		})
	}
}

func TestVersionCompatibleWith(t *testing.T) {
	tests := []struct {
		name       string
		version    Version
		required   Version
		compatible bool
	}{
		{
			name:       "exact match",
			version:    New(1, 2, 3),
			required:   New(1, 2, 3),
			compatible: true,
		},
		{
			name:       "higher build version",
			version:    New(1, 2, 4),
			required:   New(1, 2, 3),
			compatible: true,
		},
		{
			name:       "higher minor version",
			version:    New(1, 3, 0),
			required:   New(1, 2, 5),
			compatible: true,
		},
		{
			name:       "lower build version",
			version:    New(1, 2, 2),
			required:   New(1, 2, 3),
			compatible: false,
		},
		{
			name:       "lower minor version",
			version:    New(1, 1, 5),
			required:   New(1, 2, 0),
			compatible: false,
		},
		{
			name:       "different major version - higher",
			version:    New(2, 0, 0),
			required:   New(1, 9, 9),
			compatible: false,
		},
		{
			name:       "different major version - lower",
			version:    New(1, 9, 9),
			required:   New(2, 0, 0),
			compatible: false,
		},
		{
			name:       "zero versions",
			version:    New(0, 0, 0),
			required:   New(0, 0, 0),
			compatible: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.CompatibleWith(tt.required)
			if result != tt.compatible {
				t.Errorf("Version(%s).CompatibleWith(%s) = %v, expected %v",
					tt.version.String(), tt.required.String(), result, tt.compatible)
			}
		})
	}
}

func TestNew(t *testing.T) {
	v := New(1, 2, 3)
	if v.Major != 1 || v.Minor != 2 || v.Build != 3 {
		t.Errorf("New(1, 2, 3) created version with Major=%d, Minor=%d, Build=%d",
			v.Major, v.Minor, v.Build)
	}
}
