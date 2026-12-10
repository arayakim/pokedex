package main

import "github.com/arayakim/pokedex/internal/pokeapi"

func main() {
	url := "https://pokeapi.co/api/v2/location-area/"

	cfg := config{
		next:    &url,
		pokedex: make(map[string]pokeapi.Pokemon),
	}

	startRepl(&cfg)
}
