package main

import (
	"fmt"

	"github.com/arayakim/pokedex/internal/pokeapi"
)

func commandMap(cfg *config, args ...string) error {
	if cfg.next == nil {
		return fmt.Errorf("no more locations")
	}

	areas, err := pokeapi.GetLocationAreas(*cfg.next)
	if err != nil {
		return err
	}

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	cfg.next = areas.Next
	cfg.previous = areas.Previous

	return nil
}
