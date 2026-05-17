package main

import (
	"time"
	"github.com/cghaemm/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient 	pokeapi.Client
	Next			*string
	Previous		*string
	logging			bool
	pokedex			map[string]pokeapi.PokemonBase
}

func main() {
	timeout := 5 * time.Second
	interval := 30 * time.Second
	client := pokeapi.NewClient(timeout, interval)
	cfg := config{
		pokeapiClient: client,
		logging: true,
		pokedex: make(map[string]pokeapi.PokemonBase),
	}	
	StartRepl(&cfg)
}

