package pokeapi

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

const (
	baseChance          = 0.9
	baseLevel           = 100
	probabilityDecrease = 0.05
)

func determineProbability(baseExperience int) float32 {
	if baseExperience <= baseLevel {
		return baseChance * 100
	}

	probability := (baseChance - ((float32(baseExperience-baseLevel) / baseLevel) * probabilityDecrease))

	return probability * 100
}

func CatchPokemon(pokedex *Pokedex, pokemonResp *ResPokemonDetails) {

	name := pokemonResp.Forms[0].Name

	_, exists := pokedex.PokemonMap[name]
	if exists {
		fmt.Println("This pokemon is already on your pokedex")
		return
	}

	convertProbability := int(determineProbability(pokemonResp.BaseExperience))
	random := rand.Intn(convertProbability)

	if random <= convertProbability-1 {
		data, err := json.Marshal(pokemonResp)
		if err != nil {
			fmt.Println("error please try again")
			return
		}
		pokedex.Add(&name, data)
		fmt.Printf("%s was caught!\n", name)
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
}
