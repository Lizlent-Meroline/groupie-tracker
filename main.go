package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", IndexHandler)
	http.HandleFunc("/artist/", ArtistHandler)
	http.HandleFunc("/search", SearchHandler)

	// Start server
	fmt.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server failed:", err)
	}
}
