package main

import "strings"

func cleanInput(text string) []string {
	var cleanWords []string
	words := strings.Split(text, " ")

	for _, word := range words {
		tempWord := strings.ReplaceAll(word, " ", "")
		tempWord = strings.ToLower(tempWord)

		cleanWords = append(cleanWords, tempWord)
	}

	return cleanWords
}
