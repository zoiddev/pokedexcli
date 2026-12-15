package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/zoiddev/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name string
	description string
	callback func( *config) error
}

type config struct {
	pokeapiClient pokeapi.Client
	next          *string
	previous      *string
}

func cleanInput(text string) []string {
	var textSlice [] string

	if len(text) < 1{
		return textSlice
	}

	trimmedText := strings.Trim(text,"")
	slicedText := strings.Fields(trimmedText)

	for _, word := range slicedText {
		textSlice = append(textSlice, strings.Trim(strings.ToLower(word), ",!'’-"))
	} 

	return textSlice	

}

func startRepl(cfg *config){
	fmt.Println("")
	commands := map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Displays location areas in the Pokemon world",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Show pervious locations",
			callback: commandMapb,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		var input = scanner.Text()
		var words []string = cleanInput(input)
		var firstWord string = words[0] 

		cmd, exists := commands[firstWord]

		if !exists {
			fmt.Println("Unknown command")
			continue
		}
		if err := cmd.callback(cfg); err != nil {
			fmt.Println("Error:", err)
		}
		if err := scanner.Err(); err != nil {
			fmt.Println("Repl error:", err)
		}
	}
}