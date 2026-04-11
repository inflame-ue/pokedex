package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		userInput := scanner.Text()
		cleanUserInput := cleanInput(userInput)
		firstWord := cleanUserInput[0]

		fmt.Printf("Your command was: %s\n", firstWord)
	}
}
