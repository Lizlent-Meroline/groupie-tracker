package main

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

func parseTemplate(file string) (*template.Template, error) {
	return template.ParseFiles("templates/" + file)
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderError(w, 404, "Page not found")
		return
	}

	artists, err := GetArtists()
	if HandleErr(w, err, "Failed to load artists") {
		return
	}

	t, err := parseTemplate("index.html")
	if err != nil {
		renderError(w, 500, "Template error")
		return
	}
	if err = t.Execute(w, artists); err != nil {
		renderError(w, 500, "Template error")
	}
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	// extract id from url
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		renderError(w, 404, "Invalid artist ID")
		return
	}

	// --- fetch raw data ---

	artists, err := GetArtists()
	if HandleErr(w, err, "Failed to load artists") {
		return
	}

	locations, err := GetLocations()
	if HandleErr(w, err, "Failed to load locations") {
		return
	}

	dates, err := GetDates()
	if HandleErr(w, err, "Failed to load dates") {
		return
	}

	relations, err := GetRelations()
	if HandleErr(w, err, "Failed to load relations") {
		return
	}

	// --- call service; from services.go ---

	details, err := BuildArtistDetails(id, artists, locations, dates, relations)
	if err != nil {
		renderError(w, 404, err.Error())
		return
	}

	// --- generate html from template using artist data ---

	t, err := parseTemplate("artist.html")
	if err != nil {
		renderError(w, 500, "Template error")
		return
	}
	if err = t.Execute(w, details); err != nil {
		renderError(w, 500, "Template error")
	}
}

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	if query == "" {
		renderError(w, 400, "Search query is required")
		return
	}

	artists, err := GetArtists()
	if HandleErr(w, err, "Failed to load artists") {
		return
	}

	// call to service layer
	results := FilterArtists(artists, query)

	t, err := parseTemplate("search.html")
	if err != nil {
		renderError(w, 500, "Template error")
		return
	}
	err = t.Execute(w, struct {
		Query   string
		Results []Artist
	}{Query: query, Results: results})
	if err != nil {
		renderError(w, 500, "Template error")
	}
}

func renderError(w http.ResponseWriter, status int, message string) {
	t, err := parseTemplate("error.html")
	if err != nil {
		http.Error(w, message, status)
		return
	}
	w.WriteHeader(status)
	if err := t.Execute(w, map[string]interface{}{
		"Code":    status,
		"Message": message,
	}); err != nil {
		http.Error(w, message, status)
	}
}

func HandleErr(w http.ResponseWriter, err error, msg string) bool {
	if err != nil {
		renderError(w, http.StatusInternalServerError, msg)
		return true
	}
	return false
}
