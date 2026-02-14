package main

type cliCommand struct {
	name        string
	description string
	callback    func(args ...string) error
}

var commands = map[string]cliCommand{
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
		description: "Displays the name of 20 location areas in the Pokemon world",
		callback:    commandMap,
	},
	"mapb": {
		name:        "map",
		description: "Displays the name of previous 20 locations",
		callback:    commandMapB,
	},
	"explore": {
		name:        "explore",
		description: "Displays all pokemon in a area, ex: explore <area_name>",
		callback:    commandExplore,
	},
	"catch": {
		name:        "catch",
		description: "Throws a Pokeball at a Pokemon, ex: catch <Pokemon>",
		callback:    commandCatch,
	},
	"inspect": {
		name:        "inspect",
		description: "Inspects a caught pokemon, ex: inspect <Pokemon>",
		callback:    commandInspect,
	},
	"pokedex": {
		name:        "pokedex",
		description: "Shows all caught Pokemon",
		callback:    commandPokedex,
	},
}

type LocationResponse struct {
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Location `json:"results"`
}

type Location struct {
	Name string `json:"name"`
}

type PokemonEncounters struct {
	Pokemon struct {
		Name string `json:"name"`
	} `json:"pokemon"`
}

type LocationArea struct {
	Name       string              `json:"name"`
	Encounters []PokemonEncounters `json:"pokemon_encounters"`
}

type Pokemon struct {
	Experience int     `json:"base_experience"`
	Name       string  `json:"name"`
	Height     int     `json:"height"`
	Weight     int     `json:"weight"`
	Stats      []Stats `json:"stats"`
	Types      []Types `json:"types"`
}

type Stats struct {
	PokeStat struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type Types struct {
	PokeType struct {
		Name string `json:"name"`
	} `json:"type"`
}
