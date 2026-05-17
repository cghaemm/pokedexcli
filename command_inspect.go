package main

import (
	"fmt"
	"errors"
	"github.com/cghaemm/pokedexcli/internal/pokeapi"
)

func commandInspect(cfg *config, args []string) error {
	if len(args) < 1 {
		return errors.New("no pokemon name provided")
	}

	pokemonName := args[0]

	pokemon, caught := cfg.pokedex[pokemonName]
	if caught {
		printInspection(pokemon)
	} else {
		return errors.New("you have not caught that pokemon")
	}

	return nil
}

func printInspection(pokemon pokeapi.PokemonBase) {
	name := pokemon.Name
	height := pokemon.Height
	weight := pokemon.Weight
	types := pokemon.Types
	stats := pokemon.Stats

	// General Information
	fmt.Printf("Name : %s\n", name)
	fmt.Printf("Height: %d\n", height)
	fmt.Printf("Weight: %d\n", weight)
	
	// Stats
	for _, stat := range stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	// Types
	fmt.Println("Types:")
	for _, pType := range types {
		fmt.Printf("  - %s\n", pType.Type.Name)
	}
}
