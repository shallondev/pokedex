package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// Creates a scanner
	scanner := bufio.NewScanner(os.Stdin)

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

			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
