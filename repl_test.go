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
			input:    "normal test",
			expected: []string{"normal", "test"},
		},
		{
			input:    "hello world UPPERCASE",
			expected: []string{"hello", "world", "uppercase"},
		},
	}

	for _, case := range cases {
		actual := cleancleanInput(case.input)

		if len(actual) != len(case.expected) {
			t.Errorf("mismatch in slice length: %d for actual; %d for expected", len(actual), len(case.expected))
		}

		for index := range actual {
			word := actual[index]
			expectedWord := case.expected[index]

			if word != expectedWord {
				t.Error("the word: %s and the expected word: %s do not match", word, expectedWord) 
			}
		}
	}
}
