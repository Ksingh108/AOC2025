package main

import "testing"

func TestCountZeroCrossings(t *testing.T) {
	cases := []struct {
		start        int
		instructions []string
		expected     int
		name         string
	}{
		{
			start:        50,
			instructions: []string{"L68", "L30", "R48", "L5", "R60", "L55", "L1", "L99", "R14", "L82"},
			expected:     6,
			name:         "Example from prompt",
		},
		{
			start:        0,
			instructions: []string{"R1000"},
			expected:     10,
			name:         "Large right rotation",
		},
		{
			start:        99,
			instructions: []string{"L1"},
			expected:     0,
			name:         "Left wrap to zero",
		},
		{
			start:        0,
			instructions: []string{"L100"},
			expected:     1,
			name:         "Full left rotation",
		},
		{
			start:        50,
			instructions: []string{"R50"},
			expected:     1,
			name:         "Right to zero",
		},
	}

	for _, tc := range cases {
		got := CountZeroCrossings(tc.instructions)
		if got != tc.expected {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.expected)
		}
	}
}
