package main

import (
	"bufio"
	"fmt"
	"github.com/sanderbevers22/pokedexcli/internal/api"
	"github.com/sanderbevers22/pokedexcli/internal/pokecache"
	"github.com/sanderbevers22/pokedexcli/internal/repl"
	"math/rand"
	"os"
	"time"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := map[string]api.CliCommand{}
	cache := pokecache.NewCache(300 * time.Second)
	rand.Seed(time.Now().UnixNano())

	cfg := &api.Config{
		NextURL:     "https://pokeapi.co/api/v2/location-area",
		PreviousURL: "",
		Cache:       cache,
		Pokedex:     make(map[string]api.PokemonInfo),
	}

	commands["exit"] = api.CliCommand{
		Name:        "exit",
		Description: "Exit the Pokedex",
		Callback:    api.CommandExit,
	}

	commands["help"] = api.CliCommand{
		Name:        "help",
		Description: "Gives a description of all commands in the CLI",
		Callback:    api.CommandHelp(commands),
	}

	commands["map"] = api.CliCommand{
		Name:        "map",
		Description: "Outputs the next 20 locations on the map",
		Callback:    api.CommandMap,
		Config:      cfg,
	}

	commands["mapb"] = api.CliCommand{
		Name:        "mapb",
		Description: "Outputs the previous 20 locations on the map",
		Callback:    api.CommandMapBack,
		Config:      cfg,
	}

	commands["explore"] = api.CliCommand{
		Name:        "explore",
		Description: "Outputs the pokemon that can be found within an area",
		Callback:    api.CommandExplore,
		Config:      cfg,
	}

	commands["catch"] = api.CliCommand{
		Name:        "catch",
		Description: "This command tries to catch the pokemon given as an argument",
		Callback:    api.CommandCatch,
		Config:      cfg,
	}

	commands["inspect"] = api.CliCommand{
		Name:        "inspect",
		Description: "Outputs the information about the given pokemon",
		Callback:    api.CommandInspect,
		Config:      cfg,
	}

	commands["pokedex"] = api.CliCommand{
		Name:        "pokedex",
		Description: "Prints a list of the pokemon you've caught.",
		Callback:    api.CommandPokedex,
		Config:      cfg,
	}

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		cleaned := repl.CleanInput(input)
		if len(cleaned) == 0 {
			continue
		}
		command, ok := commands[cleaned[0]]

		if ok {
			err := command.Callback(command.Config, cleaned[1:])
			if err != nil {
				fmt.Printf("Ran into an error during %v, error: %v", cleaned[0], err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
