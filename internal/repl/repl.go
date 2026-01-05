package repl

import (
	"strings"
)

func CleanInput(text string) []string {
	sep := " "
	trimL := strings.TrimLeft(text, " ")
	trimR := strings.TrimRight(trimL, " ")
	words := strings.Split(strings.ToLower(trimR), sep)

	return words
}
