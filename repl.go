package main

import (
	"strings"
)

func cleanInput(text string) []string {
	var cleanWords []string
	text = strings.TrimSpace(text)
	words := strings.Split(text, " ")

	for _, word := range words {
		if word == "" {
			continue
		}

		tempWord := strings.ReplaceAll(word, " ", "")
		tempWord = strings.ToLower(tempWord)

		cleanWords = append(cleanWords, tempWord)
	}

	return cleanWords
}
