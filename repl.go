package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var nextURL *string = stringPtr("https://pokeapi.co/api/v2/location-area")
var previousURL *string = nil

// Helper to create a string pointer
func stringPtr(s string) *string {
	return &s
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
