package pokeapi


type RespLocations struct {
	Count		int			`json:"count"`
	Next		*string		`json:"next"`
	Previous	*string		`json:"previous"`
	Results		[]Location	`json:"results"`	
}

type Location struct {
	Name		*string		`json:"name"`
	URL			*string		`json:"url"`
}

type RespLocationArea struct {
	Location			Location	`json:"location"`
	Name				*string		`jsong:"name"`
	PokemonEncounters	[]struct {
		Pokemon			struct {
			Name		*string		`json:"name"`
			URL			*string		`json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}
