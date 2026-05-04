package main

import (
	"html/template"
	"net/http"
	"strings"
	"strconv"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	artists, err := GetArtists()
	if err != nil {
		http.Error(w, "Failed to load artists", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "index.html", artists)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	// extract id from url
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// --- fetch raw data ---

	artists, err := GetArtists()
	if err != nil {
		http.Error(w, "error fetching artists", 500)
		return
	}

	locations, err := GetLocations()
	if err != nil {
		http.Error(w, "error fetching locations", 500)
		return
	}

	dates, err := GetDates()
	if err != nil {
		http.Error(w, "error fetching dates", 500)
		return
	}

	relations, err := GetRelations()
	if err != nil {
		http.Error(w, "error fetching relations", 500)
		return
	}

	// --- call service; from services.go ---

	details, err := BuildArtistDetails(id, artists, locations, dates, relations)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// --- generate html from template using artist data ---
	
	err = tmpl.ExecuteTemplate(w, "artist.html", details)
	if err != nil {
		http.Error(w, "Template error", 500)
	}
}

func ErrorHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "error.html", nil)
}