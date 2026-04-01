package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU squirtle",
			expected: []string{"charmander", "bulbasaur", "pikachu", "squirtle"},
		},
		{
			input:    "      a LoT       of WHITEspaCES",
			expected: []string{"a", "lot", "of", "whitespaces"},
		},
		{
			input:    "I,just,wanna test,the text, if, this, works",
			expected: []string{"i,just,wanna", "test,the", "text,", "if,", "this,", "works"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "                            ",
			expected: []string{},
		},
	}
	for _, c := range cases {
		actual := CleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Fatalf("number of results doesn't match, expected %v, got %v", len(c.expected), len(actual))
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Fatalf("mismatch found, wanted %s, got %s", c.expected[i], actual[i])
			}
		}
	}
}
