package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type locationArea struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	var areasEndpoint = "https://pokeapi.co/api/v2/location-area/"
	if cfg.next != ""  {
		areasEndpoint = cfg.next
	}

	res, err := http.Get(areasEndpoint)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	
	locations := locationArea{}

	if err := json.NewDecoder(res.Body).Decode(&locations); err !=nil {
		return err
	}
	
	for _, loc := range locations.Results {
		fmt.Printf("%s\n", loc.Name)
	}

	if locations.Next != "" {
			cfg.previous = locations.Previous
			cfg.next = locations.Next
	}

	return nil
}

func commandMapb(cfg *config) error {
	var areasEndpoint = "https://pokeapi.co/api/v2/location-area/"
	if cfg.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}else {
		areasEndpoint = cfg.previous
	}

	res, err := http.Get(areasEndpoint)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	
	locations := locationArea{}

	if err := json.NewDecoder(res.Body).Decode(&locations); err !=nil {
		return err
	}
	cfg.next = locations.Next
	cfg.previous = locations.Previous
		
	for _, loc := range locations.Results {
		fmt.Printf("%s\n", loc.Name)
	}

	return nil
}