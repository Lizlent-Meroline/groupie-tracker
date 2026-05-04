package main

import (
	"encoding/json"
	"net/http"
	"fmt"
)

const baseURL = "https://groupietrackers.herokuapp.com/api"

// reusable fetch helper
func FetchJSON(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed request: %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

// GetArtists() API call
func GetArtists() ([]Artist, error) {
	var data []Artist
	err := FetchJSON(baseURL+"artists", &data)
	return data, err
}