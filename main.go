package main

import "github.com/zoiddev/pokedexcli/internal/pokeapi"

func main() {
	cfg := &config{
		pokeapiClient: pokeapi.NewClient(),
	}
	startRepl(cfg)
}