package main

import (
	"fmt"
)

// GetArtistsDetails combines all API data for a single artist
func GetArtistsDetails(artist Artist, locations Locations, dates Dates, relation Relation) ArtistDetails {
	return ArtistDetails {
		Artist:     artist,
		Locations:  locations.Locations,
		Dates:      dates.Dates,
		Relation:   relation.DatesLocations
	}
}
