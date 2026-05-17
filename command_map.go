package main

import (
	pk "github.com/cghaemm/pokedexcli/internal/pokeapi"
	"fmt"
	"errors"
)

func commandMap(cfg *config, argList []string) error {
	if cfg.Next == nil {
		url := pk.GetDefaultLocationAreaURL()
		cfg.Next = &url
	}
	return mapLocations(cfg, *cfg.Next)
}

func commandMapB(cfg *config, argList []string) error {
	if cfg.Previous == nil {
		/*url := pk.GetDefaultLocationAreaURL()
		cfg.Previous = &url*/
		return errors.New("You're on the first page")
	}
	return mapLocations(cfg, *cfg.Previous)
}

func mapLocations(cfg *config, pageURL string) error {	
	// logging info
	logging := cfg.logging
	if logging {
		start := logStart()
		defer logDuration(start)
	} 
	
	// functionality
	client := cfg.pokeapiClient
	resp, err := client.GetLocationAreas(pageURL)
	if err != nil {
		return err
	}
	
	cfg.Next = resp.Next
	cfg.Previous = resp.Previous
	PrintLocations(resp.Results)
	return nil
}

func PrintLocations(locations []pk.Location) {
	for _, loc := range locations {
		fmt.Println(*loc.Name)
	}
}
