package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var commands map[string]cliCommand

func cleanInput(text string) []string {
	lowercaseString := strings.ToLower(text)

	removedWhitespace := strings.TrimSpace(lowercaseString)

	stringSlice := strings.Fields(removedWhitespace)

	return stringSlice
}

func startRepl() {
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

		command, ok := commands[words[0]]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback()

		if err != nil {
			fmt.Println(err)
		}
	}
}
