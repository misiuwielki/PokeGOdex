package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MapStruct struct {
	Next     string           `json:"next"`
	Previous string           `json:"previous"`
	Results  []LocationStruct `json:"results"`
}

type LocationStruct struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func FetchLocations(url string) MapStruct {
	res, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error while making web request: %v", err)
		return MapStruct{}
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("Error while reading response: %v", err)
		return MapStruct{}
	}
	var data MapStruct
	err = json.Unmarshal(body, &data)
	if err != nil {
		fmt.Printf("Error while unmarshaling json: %v", err)
		return MapStruct{}
	}
	return data
}
