package pokeapi

import (
	"fmt"
)

const (
	baseURL = "https://pokeapi.co/api/v2"
)

func GetDefaultLocationAreaURL() string {
	limit := 20
	startingOffset := 0
	return fmt.Sprintf("%s/location-area/?limit=%d&offset=%d", baseURL, limit, startingOffset)
}

func GetLocationAreaURL(locationName string) string {
	return fmt.Sprintf("%s/location-area/%s", baseURL, locationName)
}

func GetPokemonURL(pokemonName string) string {
	return fmt.Sprintf("%s/pokemon/%s", baseURL, pokemonName)
}
