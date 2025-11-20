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
			version:  NewVersion(1, 2, 3),
			expected: "1.2.3",
		},
		{
			name:     "zero version",
			version:  NewVersion(0, 0, 0),
			expected: "0.0.0",
		},
		{
			name:     "large numbers",
			version:  NewVersion(10, 20, 30),
			expected: "10.20.30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.version.String()
			if got != tt.expected {
				t.Errorf("Version.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestCompatibleWith(t *testing.T) {
	tests := []struct {
		name     string
		v1       Version
		v2       Version
		expected bool
	}{
		{
			name:     "identical versions are compatible",
			v1:       NewVersion(1, 2, 3),
			v2:       NewVersion(1, 2, 3),
			expected: true,
		},
		{
			name:     "same major, different minor (compatible)",
			v1:       NewVersion(1, 2, 3),
			v2:       NewVersion(1, 3, 0),
			expected: true,
		},
		{
			name:     "same major, different build (compatible)",
			v1:       NewVersion(1, 2, 3),
			v2:       NewVersion(1, 2, 5),
			expected: true,
		},
		{
			name:     "different major version (incompatible)",
			v1:       NewVersion(1, 2, 3),
			v2:       NewVersion(2, 0, 0),
			expected: false,
		},
		{
			name:     "major version 0 to 1 (incompatible)",
			v1:       NewVersion(0, 9, 9),
			v2:       NewVersion(1, 0, 0),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v1.CompatibleWith(tt.v2)
			if got != tt.expected {
				t.Errorf("Version.CompatibleWith() = %v, want %v for %v and %v",
					got, tt.expected, tt.v1, tt.v2)
			}
		})
	}
}
