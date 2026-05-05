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
