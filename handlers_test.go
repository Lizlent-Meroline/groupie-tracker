package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// MockAPIClient provides test data
type MockAPIClient struct{}

func (m *MockAPIClient) GetArtists() ([]Artist, error) {
	return []Artist{
		{
			ID:           1,
			Name:         "Test Artist",
			Image:        "image.jpg",
			Members:      []string{"Member1"},
			CreationDate: 2000,
			FirstAlbum:   "Album1",
			LocationsURL: "http://test",
			DatesURL:     "http://test",
			RelationURL:  "http://test",
		},
	}, nil
}

func (m *MockAPIClient) GetLocations() ([]Locations, error) {
	return []Locations{
		{
			ID:        1,
			Locations: []string{"City1", "City2"},
		},
	}, nil
}

func (m *MockAPIClient) GetDates() ([]Dates, error) {
	return []Dates{
		{
			ID:    1,
			Dates: []string{"2024-01-01", "2024-02-01"},
		},
	}, nil
}

func (m *MockAPIClient) GetRelations() ([]Relation, error) {
	return []Relation{
		{
			ID: 1,
			DatesLocations: map[string][]string{
				"City1": {"2024-01-01"},
			},
		},
	}, nil
}

func setupMockAPI() {
	globalAPIClient = &MockAPIClient{}
}

func TestIndexHandler(t *testing.T) {
	setupMockAPI()
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	IndexHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestArtistHandler_ValidID(t *testing.T) {
	setupMockAPI()
	req := httptest.NewRequest("GET", "/artist/1", nil)
	w := httptest.NewRecorder()

	ArtistHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestArtistHandler_InvalidID(t *testing.T) {
	setupMockAPI()
	req := httptest.NewRequest("GET", "/artist/abc", nil)
	w := httptest.NewRecorder()

	ArtistHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404 status, got %d", w.Code)
	}
}
