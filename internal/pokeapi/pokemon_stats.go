package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) PokemonDetails(name *string) (ResPokemonDetails, error) {
	if name == nil {
		return ResPokemonDetails{}, fmt.Errorf("no pokemon name provided")
	}

	url := baseURL + "/pokemon/" + *name

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResPokemonDetails{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ResPokemonDetails{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return ResPokemonDetails{}, err
	}

	pokemonResp := ResPokemonDetails{}
	err = json.Unmarshal(data, &pokemonResp)
	if err != nil {
		return ResPokemonDetails{}, err
	}

	return pokemonResp, nil

}
