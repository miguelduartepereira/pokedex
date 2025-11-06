package pokeapi

type Pokedex struct {
	PokemonMap map[string]pokemon
}

type pokemon struct {
	val []byte
}

func NewPokedex() *Pokedex {
	pokedex := Pokedex{
		PokemonMap: make(map[string]pokemon),
	}

	return &pokedex
}

func (p *Pokedex) Get(key *string) ([]byte, bool) {
	pokemon, exists := p.PokemonMap[*key]
	if exists {
		return pokemon.val, true
	}
	return nil, false
}

func (p *Pokedex) Add(name *string, val []byte) {
	p.PokemonMap[*name] = pokemon{val: val}
}
