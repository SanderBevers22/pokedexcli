package repl

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello World  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{""},
		},
		{
			input:    "  PIKACHU CHarMAnder SQUIRtle  ",
			expected: []string{"pikachu", "charmander", "squirtle"},
		},
		{
			input:    "98765",
			expected: []string{"98765"},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if !reflect.DeepEqual(word, expectedWord) {
				t.Errorf("Error while cleaning input, expected: %v but instead got: %v", expectedWord, word)
			}
		}
	}
}
