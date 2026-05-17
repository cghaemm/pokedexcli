package main

import (
	"errors"
	"fmt"
	"github.com/cghaemm/pokedexcli/internal/pokeapi"
)

func commandExplore(cfg *config, args []string) error {
	if len(args) < 1 {
		return errors.New("no location argument provided")
	}
	
	// logging info
	logging := cfg.logging
	if logging {
		start := logStart()
		defer logDuration(start)
	} 

	// Set up for request
	location := args[0]
	client := cfg.pokeapiClient
	url := pokeapi.GetLocationAreaURL(location)

	// Make Request
	locationArea, err := client.GetLocationAreaInfo(url)
	if err != nil {
		return err
	}
	listPokemon(locationArea)
	return nil
}

func listPokemon(locationArea pokeapi.RespLocationArea) {
	fmt.Printf("Exploring %s...\n", *(locationArea.Name))
	fmt.Println("Found Pokemon:")

	pokemon := locationArea.PokemonEncounters
	for _, p := range pokemon {
		fmt.Printf(" - %s\n", *(p.Pokemon.Name))
	}
}
