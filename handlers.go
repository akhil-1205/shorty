package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{
		store: store,
	}
}

type ShortenRequest struct {
	URL string `json:"url"`
}

func (h *Handler) shorten(w http.ResponseWriter, req *http.Request) {
	key, err := NewCode()
	if err != nil {
		http.Error(w, "Failed to generate code", http.StatusInternalServerError)
		return
	}

	var body ShortenRequest
	err = json.NewDecoder(req.Body).Decode(&body)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	h.store.Save(key, body.URL)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{
		"code": key,
	}); err != nil {
		log.Printf("failed to write shorten response: %v", err)
	}
}

func (h *Handler) fetch(w http.ResponseWriter, req *http.Request) {

	code := req.PathValue("code")

	url, ok := h.store.Get(code)
	if !ok {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, req, url, http.StatusFound)
}
