package pokeapi

import (
	"encoding/json"
	"io"
	"fmt"
)


func (c *Client) GetLocationAreas(pageURL string) (RespLocations, error) {	
	var locations RespLocations
	
	// Check Cache
	data, exists := c.cache.Get(pageURL)
	if !exists {	
		res, err := c.httpClient.Get(pageURL)
		if err != nil {
			return locations, err
		}
		defer res.Body.Close()
		
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return locations, err
		}
		c.cache.Add(pageURL, data)
	} else {
		fmt.Println("CACHE USED!")
	}

	err := json.Unmarshal(data, &locations)
	if err != nil {
		return locations, err
	}
//	fmt.Println(locations)
//	fmt.Println((*locations.Next))
	return locations, nil
}

