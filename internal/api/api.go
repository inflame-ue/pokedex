package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/inflame-ue/pokedexcli/internal/pokecache"
)

type LocationArea struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type PokemonInArea struct {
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

func GetLocationArea(url *string, cache *pokecache.Cache) (LocationArea, error) {
	if url == nil {
		tempUrl := "https://pokeapi.co/api/v2/location-area"
		url = &tempUrl
	}

	data, ok := cache.Get(*url)
	if ok {
		var location LocationArea
		if err := json.Unmarshal(data, &location); err != nil {
			return LocationArea{}, err
		}
		return location, nil
	}

	res, err := http.Get(*url)
	if err != nil {
		return LocationArea{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, err
	}
	cache.Add(*url, body)

	var location LocationArea
	if err := json.Unmarshal(body, &location); err != nil {
		return LocationArea{}, err
	}

	return location, nil
}

func GetLocationAreaByName(locationName string, cache *pokecache.Cache) (PokemonInArea, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + locationName
	data, ok := cache.Get(url)

	if ok {
		var pokemonInArea PokemonInArea
		if err := json.Unmarshal(data, &pokemonInArea); err != nil {
			return PokemonInArea{}, err
		}
		return pokemonInArea, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return PokemonInArea{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonInArea{}, err
	}
	cache.Add(url, body)

	var pokemonInArea PokemonInArea
	if err := json.Unmarshal(body, &pokemonInArea); err != nil {
		return PokemonInArea{}, err
	}

	return pokemonInArea, nil
}
