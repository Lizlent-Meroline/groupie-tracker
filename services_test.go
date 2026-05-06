package main

import (
	"reflect"
	"testing"
)

func TestBuildArtistDetails(t *testing.T) {
	artists := []Artist{
		{
			ID:         1,
			Name:       "Coldplay",
			Members:    []string{"Chris Martin"},
			FirstAlbum: "Parachutes",
		},
	}

	locations := []Locations{
		{
			ID:        1,
			Locations: []string{"London", "Paris"},
		},
	}

	dates := []Dates{
		{
			ID:    1,
			Dates: []string{"2020-01-01", "2020-02-01"},
		},
	}

	relations := []Relation{
		{
			ID: 1,
			DatesLocations: map[string][]string{
				"London": {"2020-01-01"},
				"Paris":  {"2020-02-01"},
			},
		},
	}

	tests := []struct {
		name      string
		id        int
		locs      []Locations
		ds        []Dates
		rels      []Relation
		want      ArtistDetails
		wantError bool
	}{
		{
			name: "valid artist",
			id:   1,
			locs: locations,
			ds:   dates,
			rels: relations,
			want: ArtistDetails{
				Artist:    artists[0],
				Locations: []string{"London", "Paris"},
				Dates:     []string{"2020-01-01", "2020-02-01"},
				Relation: map[string][]string{
					"London": {"2020-01-01"},
					"Paris":  {"2020-02-01"},
				},
			},
			wantError: false,
		},
		{
			name:      "artist not found",
			id:        999,
			locs:      locations,
			ds:        dates,
			rels:      relations,
			want:      ArtistDetails{},
			wantError: true,
		},
		{
			name: "missing related data still works",
			id:   1,
			locs: []Locations{},
			ds:   []Dates{},
			rels: []Relation{},
			want: ArtistDetails{
				Artist:    artists[0],
				Locations: nil,
				Dates:     nil,
				Relation:  nil,
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildArtistDetails(tt.id, artists, tt.locs, tt.ds, tt.rels)

			if tt.wantError {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFilterArtists(t *testing.T) {
	artists := []Artist{
		{
			ID:         1,
			Name:       "Coldplay",
			Members:    []string{"Chris Martin"},
			FirstAlbum: "Parachutes",
		},
		{
			ID:         2,
			Name:       "Linkin Park",
			Members:    []string{"Chester Bennington", "Mike Shinoda"},
			FirstAlbum: "Hybrid Theory",
		},
	}

	tests := []struct {
		name  string
		query string
		want  []Artist
	}{
		{
			name:  "match by name",
			query: "cold",
			want:  []Artist{artists[0]},
		},
		{
			name:  "match by member",
			query: "chester",
			want:  []Artist{artists[1]},
		},
		{
			name:  "match by album",
			query: "hybrid",
			want:  []Artist{artists[1]},
		},
		{
			name:  "case insensitive",
			query: "COLDPLAY",
			want:  []Artist{artists[0]},
		},
		{
			name:  "no match returns nil slice",
			query: "metallica",
			want:  nil,
		},
		{
			name:  "empty query returns all (may include duplicates)",
			query: "",
			want:  artists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterArtists(artists, tt.query)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
