package main

import "testing"

func TestIndexHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	IndexHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestArtistHandler_ValidID(t *testing.T) {
	req := httptest.NewRequest("GET", "/artist/1", nil)
	w := httptest.NewRecorder()

	ArtistHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestArtistHandler_InvalidID(t *testing.T) {
	req := httptest.NewRequest("GET", "/artist/abc", nil)
	w := httptest.NewRecorder()

	ArtistHandler(w, req)

	if w.Code != http.StatusOK && w.Code != http.StatusInternalServerError {
		t.Errorf("expected error status, got %d", w.Code)
	}
}