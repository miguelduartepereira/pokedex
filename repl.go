package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/miguelduartepereira/pokedex/internal/pokeapi"
)

type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, *string) error
}

type Page struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []Item  `json:"results"`
}

type Item struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    func(c *config, parameter *string) error { return commandHelp() },
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    func(c *config, parameter *string) error { return commandExit() },
		},
		"map": {
			name:        "map",
			description: "Get the next location endpoints",
			callback:    func(c *config, parameter *string) error { return commandMapf(c) },
		},
		"unmap": {
			name:        "unmap",
			description: "Get the  previous location endpoints",
			callback:    func(c *config, parameter *string) error { return commandMapb(c) },
		},
		"explore": {
			name:        "explore",
			description: "Explore a specific location pokemon",
			callback:    func(c *config, parameter *string) error { return commandExplore(c, parameter) },
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a pokemon",
			callback:    func(c *config, parameter *string) error { return commandCatch(c, parameter) },
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon stats",
			callback:    func(c *config, parameter *string) error { return commandInspect(c, parameter) },
		},
		"pokedex": {
			name:        "pokedex",
			description: "See all caught pokemons",
			callback:    func(c *config, parameter *string) error { return commandPokedex(c) },
		},
	}
}

func startRepl(cfg *config) {

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		words := cleanInput(scanner.Text())

		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		var parameters *string
		if len(words) > 1 {
			parameters = &words[1]
		}

		command, exists := getCommands()[commandName]

		if !exists {
			fmt.Print("Unknown comman\n")
			continue
		} else {
			err := command.callback(cfg, parameters)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}
	}
}

func cleanInput(input string) []string {
	clean := strings.Fields(strings.ToLower(input))
	return clean
}
