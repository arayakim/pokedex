package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/arayakim/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	commands map[string]cliCommand
	next     *string
	previous *string
	pokedex  map[string]pokeapi.Pokemon
}

func cleanInput(text string) []string {
	lowercaseString := strings.ToLower(text)

	removedWhitespace := strings.TrimSpace(lowercaseString)

	stringSlice := strings.Fields(removedWhitespace)

	return stringSlice
}

func startRepl(cfg *config) {
	cfg.commands = map[string]cliCommand{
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
			name:        "map",
			description: "Displays the next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemon",
			callback:    commandPokedex,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		text := scanner.Text()

		words := cleanInput(text)

		if len(words) == 0 {
			continue
		}

		command, ok := cfg.commands[words[0]]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(cfg, words[1:]...)

		if err != nil {
			fmt.Println(err)
		}
	}
}
