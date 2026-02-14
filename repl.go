package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
)

var nextURL *string = stringPtr("https://pokeapi.co/api/v2/location-area")
var previousURL *string = nil

var caughtPokemon = map[string]Pokemon{}

func stringPtr(s string) *string {
	return &s
}

func commandPokedex(args ...string) error {
	fmt.Println("Your Pokedex: ")
	for _, pokemon := range caughtPokemon {
		fmt.Println(" -" + pokemon.Name)
	}

	return nil
}

func commandInspect(args ...string) error {
	// Check correct usage
	if len(args) != 1 {
		fmt.Println("Usage: catch <Pokemon>")
		return nil
	}

	if pokemon, ok := caughtPokemon[args[0]]; ok {

		fmt.Println("Name: " + pokemon.Name)
		fmt.Println("Height: " + fmt.Sprintf("%d", pokemon.Height))
		fmt.Println("Weight: " + fmt.Sprintf("%d", pokemon.Weight))
		fmt.Println("Stats: ")
		for _, stat := range pokemon.Stats {
			fmt.Println(" -" + stat.PokeStat.Name)
		}
		fmt.Println("Types: ")
		for _, stat := range pokemon.Types {
			fmt.Println(" -" + stat.PokeType.Name)
		}

		return nil
	}

	fmt.Println(args[0] + " is not yet caught!")

	return nil
}

func commandCatch(args ...string) error {
	// Check correct usage
	if len(args) != 1 {
		fmt.Println("Usage: catch <Pokemon>")
		return nil
	}

	// URL
	pokemon := args[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon

	if cachedData, ok := pokeCache.Get(url); ok {
		var data Pokemon
		err := json.Unmarshal(cachedData, &data)
		if err != nil {
			return err
		}

		fmt.Println("Throwing a Pokeball at " + data.Name + "...")
		if rand.Float64() < (50.0 / float64(data.Experience)) {
			fmt.Println(data.Name + " was caught!")
			caughtPokemon[data.Name] = data
		} else {
			fmt.Println(data.Name + " escaped!")
		}

		return nil
	}

	req, err := http.Get(url)
	if err != nil {
		return err
	}
	defer req.Body.Close()

	// Handle response
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return err
	}

	pokeCache.Add(url, body)

	// Decode JSON
	var data Pokemon
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	// Process data
	fmt.Println("Throwing a Pokeball at " + data.Name + "...")
	if rand.Float64() < (50.0 / float64(data.Experience)) {
		fmt.Println(data.Name + " was caught!")
		caughtPokemon[data.Name] = data
	} else {
		fmt.Println(data.Name + " escaped!")
	}

	return nil
}

func commandExplore(args ...string) error {
	// Check correct usage
	if len(args) != 1 {
		fmt.Println("Usage: explore <location>")
		return nil
	}

	// URL
	location := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + location

	if cachedData, ok := pokeCache.Get(url); ok {
		var data LocationArea
		err := json.Unmarshal(cachedData, &data)
		if err != nil {
			return err
		}

		fmt.Println("Exploring" + data.Name + "...")
		fmt.Println("Found Pokemon:")
		for _, enc := range data.Encounters {
			fmt.Println(" -" + enc.Pokemon.Name)
		}

		return nil
	}

	// HTTP request
	req, err := http.Get(url)
	if err != nil {
		return err
	}
	defer req.Body.Close()

	// Handle response
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return err
	}

	pokeCache.Add(url, body)

	// Decode JSON
	var data LocationArea
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	// Process data
	fmt.Println("Exploring " + data.Name + "...")
	fmt.Println("Found Pokemon:")
	for _, enc := range data.Encounters {
		fmt.Println(" -" + enc.Pokemon.Name)
	}

	return nil

}

func commandMapB(args ...string) error {
	if previousURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	if cachedData, ok := pokeCache.Get(*previousURL); ok {
		var data LocationResponse
		err := json.Unmarshal(cachedData, &data)
		if err != nil {
			return err
		}

		nextURL = data.Next
		previousURL = data.Previous

		for _, loc := range data.Results {
			fmt.Println(loc.Name)
		}
		return nil
	}

	req, err := http.Get(*previousURL)
	if err != nil {
		return err
	}
	defer req.Body.Close()

	// After reading the response body
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return err
	}

	// Add to cache before unmarshaling
	pokeCache.Add(*nextURL, body)

	// Now unmarshal from body
	var data LocationResponse
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	// Update pagination URLs for next time
	nextURL = data.Next
	previousURL = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandMap(args ...string) error {
	if nextURL == nil {
		fmt.Println("you're on the last page")
		return nil
	}

	// Check if already cached
	if cachedData, ok := pokeCache.Get(*nextURL); ok {
		var data LocationResponse
		err := json.Unmarshal(cachedData, &data)
		if err != nil {
			return err
		}

		nextURL = data.Next
		previousURL = data.Previous

		for _, loc := range data.Results {
			fmt.Println(loc.Name)
		}
		return nil
	}

	req, err := http.Get(*nextURL)
	if err != nil {
		return err
	}
	defer req.Body.Close()

	// After reading the response body
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return err
	}

	// Add to cache before unmarshaling
	pokeCache.Add(*nextURL, body)

	// Now unmarshal from body
	var data LocationResponse
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}

	// Update pagination URLs for next time
	nextURL = data.Next
	previousURL = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandHelp(args ...string) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex")
	return nil
}

func commandExit(args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func cleanInput(text string) []string {
	s := make([]string, 0)

	s = strings.Fields(strings.ToLower(text))

	return s
}
