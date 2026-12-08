package main

import (
    "strings"
    "bufio"
    "fmt"
    "os"
)

type cliCommand struct {
    name        string
    description string
    callback    func() error
}

func cleanInput(text string) []string {
	lowercaseString := strings.ToLower(text)

	removedWhitespace := strings.TrimSpace(lowercaseString)

	stringSlice := strings.Fields(removedWhitespace)

	return stringSlice
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		text := scanner.Text()

		words := cleanInput(text)

		if len(words) == 0 {
    		continue
		}

		fmt.Println("Your command was:", words[0])
	}
}
