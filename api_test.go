package main

import "testing"

func TestGetArtists(t *testing.T) {
	artists, err := GetArtists()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(artists) == 0 {
		t.Fatalf("expected artists, got empty slice")
	}
}
func TestGetLocations(t *testing.T) {
	locations, err := GetLocations()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(locations) == 0 {
		t.Fatalf("expected locations, got empty slice")
	}
}

func TestGetDates(t *testing.T) {
	dates, err := GetDates()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(dates) == 0 {
		t.Fatalf("expected dates, got empty slice")
	}
}

func TestGetRelations(t *testing.T) {
	relations, err := GetRelations()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(relations) == 0 {
		t.Fatalf("expected relations, got empty slice")
	}
}