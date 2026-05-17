package pokeapi

import (
	"fmt"
	"encoding/json"
	"io"
)

func (c *Client) GetLocationAreaInfo(pageURL string) (RespLocationArea, error) {
	var locArea RespLocationArea
	data, exists := c.cache.Get(pageURL)
	if !exists {
		resp, err := c.httpClient.Get(pageURL)
		if err != nil {
			return locArea, err
		}
		defer resp.Body.Close()

		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return locArea, err
		}
		c.cache.Add(pageURL, data)
	} else {
		fmt.Println("CACHE USED!")
	}

	err := json.Unmarshal(data, &locArea)
	if err != nil {
		return locArea, err
	}

	return locArea, nil 
}
