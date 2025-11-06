package main

import "fmt"

func commandPokedex(cfg *config) error {
	pokedex := cfg.pokeapiClient.Pokedex

	fmt.Println("Your Pokedex:")
	for name, _ := range pokedex.PokemonMap {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
