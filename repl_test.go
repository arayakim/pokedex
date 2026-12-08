package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
    		input:    "Charmander Bulbasaur PIKACHU",
      		expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
    		input:    "hello",
      		expected: []string{"hello"},
		},
		{
    		input:    "hello     world",
      		expected: []string{"hello", "world"},
		},
		{
    		input:    "   ",
      		expected: []string{},
		},
		{
    		input:    "",
      		expected: []string{},
		},
	}

	for _, c := range cases {
    actual := cleanInput(c.input)

    if len(actual) != len(c.expected) {
        t.Errorf("length mismatch: expected %d, got %d", len(c.expected), len(actual))
        continue
    }

    for i := range actual {
        if actual[i] != c.expected[i] {
            t.Errorf("word mismatch: expected %q, got %q", c.expected[i], actual[i])
        }
    }
	}
}
