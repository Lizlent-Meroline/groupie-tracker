package main

import (
	"fmt"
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
		return ArtistDetails{}, fmt.Errorf("artist not forund")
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
