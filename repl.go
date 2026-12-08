package main

import (
    "strings"
)

func cleanInput(text string) []string {
	lowercaseString := strings.ToLower(text)

	removedWhitespace := strings.TrimSpace(lowercaseString)

	stringSlice := strings.Fields(removedWhitespace)

	return stringSlice
}
