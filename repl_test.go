package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "     ",
			expected: []string{},
		},
		{
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  Hello  World  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		// Check length first
		if len(actual) != len(c.expected) {
			t.Errorf(
				"cleanInput(%q) length mismatch: expected %d, got %d",
				c.input,
				len(c.expected),
				len(actual),
			)
			continue
		}

		// Check each element
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf(
					"cleanInput(%q)[%d] mismatch: expected %q, got %q",
					c.input,
					i,
					c.expected[i],
					actual[i],
				)
			}
		}
	}
}
