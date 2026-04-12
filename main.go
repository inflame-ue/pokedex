package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/inflame-ue/pokedexcli/internal"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
	config      *configType
}

type configType struct {
	Next     string
	Previous string
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for name, command := range commands {
		fmt.Printf("%s: %s\n", name, command.description)
	}

	return nil
}

func commandMap() error {
	fmt.Printf("%#v", internal.GetLocationArea())
	return nil
}

func commandBMap() error {
	return nil
}

var commands map[string]cliCommand

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "help",
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"bmap": {
			name:        "bmap",
			description: "Displays the previous 20 locations in the Pokemon world",
			callback:    commandBMap,
		},
	}

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		userInput := scanner.Text()
		cleanUserInput := cleanInput(userInput)

		if len(cleanUserInput) == 0 {
			continue
		}

		firstWord := cleanUserInput[0]

		command, ok := commands[firstWord]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback()
		if err != nil {
			fmt.Printf("error: %v", err)
		}
	}
}
