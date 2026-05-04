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

// --- Specific API calls ---

func GetArtists() ([]Artist, error) {
	var data []Artist
	err := FetchJSON(baseURL+"/artists", &data)
	return data, err
}

func GetLocations() ([]Locations, error) {
	var data struct {
		Index []Locations `json:"index"`
	}
	err := FetchJSON(baseURL+"/locations", &data)
	return data.Index, err
}

func GetDates() ([]Dates, error) {
	var data struct {
		Index []Dates `json:"index"`
	}
	err := FetchJSON(baseURL+"/dates", &data)
	return data.Index, err
}

func GetRelations() ([]Relation, error) {
	var data struct {
		Index []Relation `json:"index"`
	}
	err := FetchJSON(baseURL+"/relation", &data)
	return data.Index, err
}
