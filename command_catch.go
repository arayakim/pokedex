package main

import (
	"fmt"
	"math/rand"

	"github.com/arayakim/pokedex/internal/pokeapi"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a Pokemon name")
	}

	pokemonName := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemon, err := pokeapi.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	catchChance := 100 - pokemon.BaseExperience/10

	if rand.Intn(100) >= catchChance {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	cfg.pokedex[pokemon.Name] = pokemon

	fmt.Printf("%s was caught!\n", pokemon.Name)

	return nil
}
