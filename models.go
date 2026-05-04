package main

// Artist represents basic artist/band info
type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	LocationsURL string   `json:"locations"`
	DatesURL     string   `json:"dates"`
	RelationURL  string   `json:"relations"`
	test         string   
}

// Locations represents concert locations
type Locations struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
}

// Dates represents concert dates
type Dates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

// Relation links locations with dates
type Relation struct {
	ID             int                 `json:"id"`
	// key = locations and values = list of dates
	DatesLocations map[string][]string `json:"datesLocations"` 
}

// ArtistDetails combines all related data for easier use in handlers/templates
type ArtistDetails struct {
	Artist    Artist
	Locations []string
	Dates     []string
	Relation  map[string][]string
}
