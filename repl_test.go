package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input:   "  hello     world       ",
			expected: []string{"hello", "world"},
		},
		{
			input: "Charmander Bulbasaur  PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input: "                      ",
			expected: []string{},
		},
		{
			input: "char char   MANDER!!    ",
			expected: []string{"char", "char", "mander!!"},
		},
		{
			input: "          Pikachu says hello",
			expected: []string{"pikachu", "says", "hello"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf(`Length of results do not match. Got %d; Expected %d
			Actual Result: %v,
			Expected Result: %v
			`, len(actual), len(c.expected), actual, c.expected)
		}

		for i, _ := range actual {
			actualWord := actual[i]	
			expectedWord := c.expected[i]
			if actualWord != expectedWord {
				t.Errorf(`
				Words do not match at index %d. Got %s; Expected %s
				Actual Result: %v,
				Expected Result: %v`, i, actualWord, expectedWord, actual, c.expected)
			}
		}
	}
}
