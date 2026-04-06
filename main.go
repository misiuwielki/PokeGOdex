package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/misiuwielki/PokeGOdex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *ConfigStruct) error
}

type ConfigStruct struct {
	previous string
	next     string
}

var offset = "0"

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 location areas",
			callback:    commandMapb,
		},
	}
}

func commandExit(config *ConfigStruct) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *ConfigStruct) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandMap(config *ConfigStruct) error {
	var url string
	url = config.next
	if config.next == "" {
		url = "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	}
	data := pokeapi.FetchLocations(url)
	config.next = data.Next
	config.previous = data.Previous
	for _, location := range data.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func commandMapb(config *ConfigStruct) error {
	var url string
	url = config.previous
	if config.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	data := pokeapi.FetchLocations(url)
	config.next = data.Next
	config.previous = data.Previous
	for _, location := range data.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func main() {
	config := &ConfigStruct{}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := CleanInput(input)
		command := cleanedInput[0]
		commandS, ok := getCommands()[command]
		if ok {
			commandS.callback(config)
		} else {
			fmt.Println("Unknown command. Type help for list of commands")
		}
	}
}
