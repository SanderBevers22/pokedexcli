package api

import(
	"fmt"
	"io"
	"os"
	"net/http"
	"encoding/json"
	"github.com/sanderbevers22/pokedexcli/internal/pokecache"
)

type locationSpecificInfo struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type locationAreaRef struct{
	Name string `json:"name"`
	URL string `json:"url"`
}

type locationAreaPage struct{
	Count int `json:"count"`
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []locationAreaRef `json:"results"`
}

type CliCommand struct{
	Name string
	Description string
	Callback func(*Config,[]string)error
	Config *Config
}

type Config struct{
	NextURL string
	PreviousURL string
	Cache *pokecache.Cache
}

func CommandExit(cfg *Config,args []string)error{
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func CommandHelp(commands map[string]CliCommand)func(cfg *Config,args []string)error{
	return func(cfg *Config,args []string)error{
		fmt.Println("Welcome to the Pokedex!")
		fmt.Println("Usage:")

		for _,command := range commands{
			fmt.Printf("%s: %s\n",command.Name,command.Description)
		}
		return nil
	}
}

func CommandMap(cfg *Config,args []string) error{
	if cfg.NextURL == "" {
		fmt.Println("You're on the last page.")
		return nil
	}
	
	if data,ok:=cfg.Cache.Get(cfg.NextURL); ok{
		fmt.Println("Cache hit!")
		return printLocations(data,cfg)
	}
	
	fmt.Println("Cache miss!")
	resp, err := http.Get(cfg.NextURL)
	if err != nil{
		return err
	}
	
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return err
	}

	cfg.Cache.Add(cfg.NextURL,body)
	
	return printLocations(body,cfg)
}

func printLocations(data []byte, cfg *Config)error{
	var result locationAreaPage
	if err := json.Unmarshal(data,&result); err != nil{
		return err
	}

	for _, loc := range result.Results{
		fmt.Println(loc.Name)
	}

	cfg.NextURL = result.Next
	cfg.PreviousURL = result.Previous

	return nil
}

func CommandMapBack(cfg *Config,args []string) error{
	if cfg.PreviousURL == "" {
		fmt.Println("You're on the first page")
		return nil
	}

	if data, ok:= cfg.Cache.Get(cfg.PreviousURL); ok{
		fmt.Println("Cache Hit!")
		return printLocations(data,cfg)
	}

	fmt.Println("Cache miss!")
	resp, err := http.Get(cfg.PreviousURL)
	if err != nil{
		return err
	}
	
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return err
	}

	cfg.Cache.Add(cfg.PreviousURL,body)
	return printLocations(body,cfg)
}

func printPokemonForLocation(data []byte)error{
	var	location locationSpecificInfo

	if err := json.Unmarshal(data,&location); err!=nil{
		return err
	}
	
	fmt.Println("Found Pokemon:")
	for _,encounter := range location.PokemonEncounters{
		fmt.Printf("- %s\n",encounter.Pokemon.Name)
	}

	return nil
}

func CommandExplore(cfg *Config,args []string)error{
	if args[0] == "" {
		return fmt.Errorf("Please enter the name of a location to explore.")
	}

	areaName := args[0]
	baseURL := "https://pokeapi.co/api/v2/location-area/"
	locURL := baseURL+areaName
	
	fmt.Printf("Exploring location: %s\n",areaName)
	if data, ok := cfg.Cache.Get(locURL); ok{
		fmt.Println("Cache Hit!")
		return printPokemonForLocation(data)
	}

	fmt.Println("Cache miss!")
	resp, err := http.Get(locURL)
	if err != nil{
		return err
	}
	
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return err
	}

	cfg.Cache.Add(locURL,body)
	return printPokemonForLocation(body)
}
