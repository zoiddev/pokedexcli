package main

import (
	"fmt"
)

// Would like a way to iterate through all registered commands
// using the dedcription field as output.

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("help: Displays this help message")
	fmt.Println("map:  Displays the location areas in the Pokemon world")
	fmt.Println("mapb: Go backwards through the list of the location areas in the Pokemon world")
	fmt.Println("exit: Exit the Pokedex")

	return nil
}
