package pokeapi

import (
	"net/http"
	"time"

	"github.com/miguelduartepereira/pokedex/pokecache"
)

// Client -
type Client struct {
	httpClient http.Client
	Cache      *pokecache.Cache
	Pokedex    *Pokedex
}

// NewClient -
func NewClient(timeout time.Duration, cacheInterval time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		Cache:   pokecache.NewCache(cacheInterval),
		Pokedex: NewPokedex(),
	}
}
