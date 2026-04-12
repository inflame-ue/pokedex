package internal

import (
	"encoding/json"
	"log"
	"net/http"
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

func GetLocationArea(url *string) LocationArea {
	if url == nil {
		tempUrl := "https://pokeapi.co/api/v2/location-area"
		url = &tempUrl
	}

	res, err := http.Get(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	var locations LocationArea
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&locations); err != nil {
		log.Fatal(err)
	}

	return locations
}
