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
