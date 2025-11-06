package main

import (
	"fmt"

	"github.com/miguelduartepereira/pokedex/internal/pokeapi"
)

func commandCatch(cfg *config, parameter *string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", *parameter)

	pokemonResp, err := cfg.pokeapiClient.PokemonDetails(parameter)

	if err != nil {
		return err
	}

	pokeapi.CatchPokemon(cfg.pokeapiClient.Pokedex, &pokemonResp)

	return nil
}
