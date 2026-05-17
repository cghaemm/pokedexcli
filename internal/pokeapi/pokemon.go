package pokeapi

import (
	"io"
	"encoding/json"
)

func (c *Client) GetPokemonInfo(pageURL string) (PokemonBase, error) {
	var pBase PokemonBase
	data, exists := c.cache.Get(pageURL)
	if !exists {
		resp, err := c.httpClient.Get(pageURL)
		if err != nil {
			return pBase, err
		}
		defer resp.Body.Close()

		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return pBase, err
		}
		c.cache.Add(pageURL, data)
	}

	err := json.Unmarshal(data, &pBase)
	if err != nil {
		return pBase, err
	}

	return pBase, nil
}
