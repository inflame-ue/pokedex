package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/inflame-ue/pokedexcli/internal/api"
	internal "github.com/inflame-ue/pokedexcli/internal/api"
	"github.com/inflame-ue/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(conf *config, params ...string) error
}

type config struct {
	Next      *string
	Previous  *string
	DataCache *pokecache.Cache
}

func commandExit(conf *config, params ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

var pokedex = make(map[string]internal.Pokemon)

func commandHelp(conf *config, params ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for name, command := range commands {
		fmt.Printf("%s: %s\n", name, command.description)
	}

	return nil
}

func commandMap(conf *config, params ...string) error {
	locationArea, err := api.GetLocationArea(conf.Next, conf.DataCache)

	if err != nil {
		return err
	}

	conf.Next = locationArea.Next
	conf.Previous = locationArea.Previous

	for _, area := range locationArea.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMapB(conf *config, params ...string) error {
	if conf.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	locationArea, err := internal.GetLocationArea(conf.Previous, conf.DataCache)

	if err != nil {
		return err
	}

	conf.Next = locationArea.Next
	conf.Previous = locationArea.Previous

	for _, area := range locationArea.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandExplore(conf *config, params ...string) error {
	locationArea := params[0]
	if len(locationArea) == 0 {
		return fmt.Errorf("please provide the location area name")
	}

	fmt.Printf("Exploring %s...\n", locationArea)

	pokemonInArea, err := internal.GetLocationAreaByName(locationArea, conf.DataCache)

	if err != nil {
		return fmt.Errorf("failed to find pokemon in specified location: %v", err)
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range pokemonInArea.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(conf *config, params ...string) error {
	pokemonName := params[0]
	if len(pokemonName) == 0 {
		return fmt.Errorf("please specify the pokemon name")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemon, err := internal.GetPokemonInformation(pokemonName)

	if err != nil {
		return fmt.Errorf("error when fetching pokemon information: %v", err)
	}

	baseExperience := pokemon.BaseExperience
	chance := rand.IntN(baseExperience)
	threshold := 40

	if chance < threshold {
		pokedex[pokemonName] = pokemon
		fmt.Printf("%s was caught!\n", pokemonName)
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandInspect(conf *config, params ...string) error {
	if len(params) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}

	pokemonName := params[0]
	if len(pokemonName) == 0 {
		return fmt.Errorf("please provide a non-empty pokemon name")
	}

	pokemon, ok := pokedex[pokemonName]

	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemonName)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")

	for _, stat := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, type_ := range pokemon.Types {
		fmt.Printf(" - %s\n", type_.Type.Name)
	}

	return nil
}

func commandPokedex(conf *config, params ...string) error {
	if len(pokedex) == 0 {
		fmt.Println("there are no pokemon in the pokedex, you have to catch some!")
		return nil
	}

	fmt.Println("Your pokedex:")
	for pokemonName := range pokedex {
		fmt.Printf(" - %s\n", pokemonName)
	}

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
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 locations in the Pokemon world",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "List all the Pokemon present in a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon! Catching Pokemon adds them to the Pokedex.",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Display information about a pokemon, if the pokemon have been caugh and is in the pokedex.",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display all pokemon that are in the pokedex.",
			callback:    commandPokedex,
		},
	}
	conf := config{
		Next:      nil,
		Previous:  nil,
		DataCache: pokecache.NewCache(5 * time.Second),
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

		var params []string
		if len(cleanUserInput) > 1 {
			params = cleanUserInput[1:]
		} else {
			params = []string{}
		}

		command, ok := commands[firstWord]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(&conf, params...)
		if err != nil {
			fmt.Printf("error: %v\n", err)
		}
	}
}
