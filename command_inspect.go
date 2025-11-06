package main

import (
	"encoding/json"
	"fmt"

	"github.com/miguelduartepereira/pokedex/internal/pokeapi"
)

func commandInspect(cfg *config, parameter *string) error {
	data, exists := cfg.pokeapiClient.Pokedex.Get(parameter)

	if exists {
		var pokemon pokeapi.ResPokemonDetails
		err := json.Unmarshal(data, &pokemon)

		if err != nil {
			return nil
		}

		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		fmt.Println("Stats:")
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}

		fmt.Println("Types:")
		for _, types := range pokemon.Types {
			fmt.Printf("  - %s\n", types.Type.Name)
		}

		return nil
	}

	fmt.Println("you have not caught that pokemon")
	return nil
}
