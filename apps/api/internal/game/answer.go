package game

import (
	"strings"
	"unicode"
)

// checkAnswer refuses numbers and either end of the scale. End words match as
// whole words, so "laundry" is fine for dry / wet.
func checkAnswer(answer, low, high string) error {
	if answer == "" {
		return ErrAnswerEmpty
	}
	if strings.ContainsFunc(answer, unicode.IsNumber) {
		return ErrAnswerNumber
	}
	words := spacedWords(answer)
	if strings.Contains(words, spacedWords(low)) || strings.Contains(words, spacedWords(high)) {
		return ErrAnswerEndWord
	}
	return nil
}

// spacedWords lowercases text and puts one space around every word.
func spacedWords(s string) string {
	words := strings.FieldsFunc(strings.ToLower(s), func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsMark(c)
	})
	return " " + strings.Join(words, " ") + " "
}
