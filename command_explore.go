package main

import "fmt"

func commandExplore(cfg *config, parameter *string) error {
	fmt.Printf("Exploring %s\n", *parameter)

	locationDetails, err := cfg.pokeapiClient.LocationDetails(parameter)

	if err != nil {
		return err
	}

	for _, pokemon := range locationDetails.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}

	return nil
}
