package main

import "fmt"

func commandMap(cfg *config) error {
	return printLocations(cfg, cfg.next)
}

func commandMapb(cfg *config) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	return printLocations(cfg, cfg.previous)
}

func printLocations(cfg *config, pageURL *string) error {
	locations, err := cfg.pokeapiClient.ListLocations(pageURL)
	if err != nil {
		return err
	}

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	return nil
}