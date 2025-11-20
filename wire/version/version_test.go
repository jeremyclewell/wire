package version

import "testing"

// TestVersionString testeth the String() method of Version.
func TestVersionString(t *testing.T) {
	tests := []struct {
		name     string
		version  Version
		expected string
	}{
		{
			name:     "basic version",
			version:  New(1, 2, 3),
			expected: "1.2.3",
		},
		{
			name:     "zero version",
			version:  New(0, 0, 0),
			expected: "0.0.0",
		},
		{
			name:     "large numbers",
			version:  New(10, 20, 30),
			expected: "10.20.30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.version.String(); got != tt.expected {
				t.Errorf("Version.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// TestCompatibleWith testeth version compatibility logic.
func TestCompatibleWith(t *testing.T) {
	tests := []struct {
		name     string
		v1       Version
		v2       Version
		expected bool
	}{
		{
			name:     "same major version - compatible",
			v1:       New(1, 2, 3),
			v2:       New(1, 3, 4),
			expected: true,
		},
		{
			name:     "different major version - incompatible",
			v1:       New(1, 2, 3),
			v2:       New(2, 2, 3),
			expected: false,
		},
		{
			name:     "exact same version - compatible",
			v1:       New(1, 2, 3),
			v2:       New(1, 2, 3),
			expected: true,
		},
		{
			name:     "different minor same major - compatible",
			v1:       New(3, 1, 0),
			v2:       New(3, 5, 2),
			expected: true,
		},
		{
			name:     "zero major versions - compatible",
			v1:       New(0, 1, 0),
			v2:       New(0, 2, 0),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v1.CompatibleWith(tt.v2); got != tt.expected {
				t.Errorf("Version.CompatibleWith() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// TestEqual testeth version equality.
func TestEqual(t *testing.T) {
	tests := []struct {
		name     string
		v1       Version
		v2       Version
		expected bool
	}{
		{
			name:     "identical versions",
			v1:       New(1, 2, 3),
			v2:       New(1, 2, 3),
			expected: true,
		},
		{
			name:     "different build",
			v1:       New(1, 2, 3),
			v2:       New(1, 2, 4),
			expected: false,
		},
		{
			name:     "different minor",
			v1:       New(1, 2, 3),
			v2:       New(1, 3, 3),
			expected: false,
		},
		{
			name:     "different major",
			v1:       New(1, 2, 3),
			v2:       New(2, 2, 3),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v1.Equal(tt.v2); got != tt.expected {
				t.Errorf("Version.Equal() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// TestGreaterThan testeth version comparison.
func TestGreaterThan(t *testing.T) {
	tests := []struct {
		name     string
		v1       Version
		v2       Version
		expected bool
	}{
		{
			name:     "greater major",
			v1:       New(2, 0, 0),
			v2:       New(1, 9, 9),
			expected: true,
		},
		{
			name:     "greater minor same major",
			v1:       New(1, 3, 0),
			v2:       New(1, 2, 9),
			expected: true,
		},
		{
			name:     "greater build same major and minor",
			v1:       New(1, 2, 5),
			v2:       New(1, 2, 4),
			expected: true,
		},
		{
			name:     "equal versions",
			v1:       New(1, 2, 3),
			v2:       New(1, 2, 3),
			expected: false,
		},
		{
			name:     "lesser version",
			v1:       New(1, 2, 3),
			v2:       New(1, 2, 4),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v1.GreaterThan(tt.v2); got != tt.expected {
				t.Errorf("Version.GreaterThan() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// TestLessThan testeth version less-than comparison.
func TestLessThan(t *testing.T) {
	tests := []struct {
		name     string
		v1       Version
		v2       Version
		expected bool
	}{
		{
			name:     "lesser major",
			v1:       New(1, 9, 9),
			v2:       New(2, 0, 0),
			expected: true,
		},
		{
			name:     "lesser minor same major",
			v1:       New(1, 2, 9),
			v2:       New(1, 3, 0),
			expected: true,
		},
		{
			name:     "lesser build same major and minor",
			v1:       New(1, 2, 4),
			v2:       New(1, 2, 5),
			expected: true,
		},
		{
			name:     "equal versions",
			v1:       New(1, 2, 3),
			v2:       New(1, 2, 3),
			expected: false,
		},
		{
			name:     "greater version",
			v1:       New(1, 2, 4),
			v2:       New(1, 2, 3),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v1.LessThan(tt.v2); got != tt.expected {
				t.Errorf("Version.LessThan() = %v, want %v", got, tt.expected)
			}
		})
	}
}
