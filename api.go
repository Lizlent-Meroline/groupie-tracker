package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const baseURL = "https://groupietrackers.herokuapp.com/api"

// APIClient interface for dependency injection
type APIClient interface {
	GetArtists() ([]Artist, error)
	GetLocations() ([]Locations, error)
	GetDates() ([]Dates, error)
	GetRelations() ([]Relation, error)
}

// DefaultAPIClient implements APIClient
type DefaultAPIClient struct{}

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
	return globalAPIClient.GetArtists()
}

func (c *DefaultAPIClient) GetArtists() ([]Artist, error) {
	var data []Artist
	err := FetchJSON(baseURL+"/artists", &data)
	return data, err
}

func GetLocations() ([]Locations, error) {
	return globalAPIClient.GetLocations()
}

func (c *DefaultAPIClient) GetLocations() ([]Locations, error) {
	var data struct {
		Index []Locations `json:"index"`
	}
	err := FetchJSON(baseURL+"/locations", &data)
	return data.Index, err
}

func GetDates() ([]Dates, error) {
	return globalAPIClient.GetDates()
}

func (c *DefaultAPIClient) GetDates() ([]Dates, error) {
	var data struct {
		Index []Dates `json:"index"`
	}
	err := FetchJSON(baseURL+"/dates", &data)
	return data.Index, err
}

func GetRelations() ([]Relation, error) {
	return globalAPIClient.GetRelations()
}

func (c *DefaultAPIClient) GetRelations() ([]Relation, error) {
	var data struct {
		Index []Relation `json:"index"`
	}
	err := FetchJSON(baseURL+"/relation", &data)
	return data.Index, err
}

var globalAPIClient APIClient = &DefaultAPIClient{}
