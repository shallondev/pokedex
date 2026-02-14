package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/shallondev/pokedexcli/internal/pokecache"
)

var pokeCache *pokecache.Cache

func main() {
	// Creates a scanner
	scanner := bufio.NewScanner(os.Stdin)

	pokeCache = pokecache.NewCache(5 * time.Minute)

	for {
		fmt.Print("Pokedex > ")
		// Checks for input
		if scanner.Scan() {
			// Returns input as string
			line := scanner.Text()

			// Cleans input
			words := cleanInput(line)
			if len(words) == 0 {
				continue
			}

			command, ok := commands[words[0]]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}

			args := []string{}
			args = words[1:]

			err := command.callback(args...)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
