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
	if HandleErr(w, err, "Failed to load artists") {
		return
	}

	err = tmpl.ExecuteTemplate(w, "index.html", artists)
	if err != nil {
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

	err = tmpl.ExecuteTemplate(w, "artist.html", details)
	if err != nil {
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
	err = tmpl.ExecuteTemplate(w, "index.html", results)
	if err != nil {
		renderError(w, 500, "Template error")
	}
}

func renderError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	tmpl.ExecuteTemplate(w, "error.html", map[string]interface{}{
		"Code":    status,
		"Message": message,
	})
}

func HandleErr(w http.ResponseWriter, err error, msg string) bool {
	if err != nil {
		renderError(w, http.StatusInternalServerError, msg)
		return true
	}
	return false
}
