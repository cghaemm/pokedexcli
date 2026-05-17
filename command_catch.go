package main

import (
	"fmt"
	"github.com/cghaemm/pokedexcli/internal/pokeapi"
	"math/rand"
)

func commandCatch(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("no pokemon name provided in arguments")
	}

	client := cfg.pokeapiClient
	pokemonName := args[0]
	url := pokeapi.GetPokemonURL(pokemonName)

	pokemon, err := client.GetPokemonInfo(url)
	if err != nil {
		return err
	}

	attemptCatch(cfg, pokemon)

	return nil
}

func attemptCatch(cfg *config, pokemon pokeapi.PokemonBase) {
	name := pokemon.Name
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	isCaught := testCatch(pokemon)
	if isCaught {
		fmt.Printf("%s was caught!\n", name)
		cfg.pokedex[name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
}

func testCatch(pokemon pokeapi.PokemonBase) bool {
	baseExperience := pokemon.BaseExperience
	deltaExp := 150
	totalExp := baseExperience + deltaExp
	chance := rand.Intn(totalExp)
	fmt.Printf("Chance Result: %d\n", chance)
	fmt.Printf("Goal: %d\n", baseExperience)
	fmt.Printf("Total Exp: %d\n", totalExp)
	return chance >= baseExperience
}
