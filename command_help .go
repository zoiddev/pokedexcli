package main

import (
	"fmt"
)

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!\n")
	fmt.Println("Usage:\n")
	fmt.Println("help: Displays this help message")
	fmt.Println("map:  Displays the location areas in the Pokemon world")
	fmt.Println("mapb: Go backwards through the list of the location areas in the Pokemon world")
	fmt.Println("exit: Exit the Pokedex\n")

	return nil
}