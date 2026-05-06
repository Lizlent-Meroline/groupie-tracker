package main

import (
	"fmt"
	"strings"
)

// BuildArtistDetails assembles full data for one artist by ID
func BuildArtistDetails(
	id int,
	artists []Artist,
	locations []Locations,
	dates []Dates,
	relations []Relation,
) (ArtistDetails, error) {

	var artist Artist
	found := false

	// 1. Find artis
	for _, a := range artists {
		if a.ID == id {
			artist = a
			found = true
			break
		}
	}

	if !found {
		return ArtistDetails{}, fmt.Errorf("artist not found")
	}

	// 2. Find matching location data
	var loc Locations
	for _, l := range locations {
		if l.ID == id {
			loc = l
			break
		}
	}

	// 3. Find matching dates
	var d Dates
	for _, dt := range dates {
		if dt.ID == id {
			d = dt
			break
		}
	}

	// 4. Find matching relations
	var r Relation
	for _, rel := range relations {
		if rel.ID == id {
			r = rel
			break
		}
	}

	// 5. Build final object
	result := ArtistDetails {
		Artist: artist,
		Locations: loc.Locations,
		Dates: d.Dates,
		Relation: r.DatesLocations,
	}

	return result, nil
}

// Function to filter artists
func FilterArtists(artists []Artist, query string) []Artist {
	query = strings.ToLower(query)
	var result []Artist

	for _, a := range artists {
		// Match artist name
		if strings.Contains(strings.ToLower(a.Name), query) {
			result = append(result, a)
			continue
		}
		// Match members
		for _, m := range a.Members {
			if strings.Contains(strings.ToLower(m), query) {
				result = append(result, a)
				break
			}
		}
		// Match album
		if strings.Contains(strings.ToLower(a.FirstAlbum), query) {
			result = append(result, a)
		}
	}

	return result
}
