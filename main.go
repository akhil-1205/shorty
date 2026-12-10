package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	store := NewStore()
	h := NewHandler(store)

	http.HandleFunc("POST /shorten", h.shorten)
	http.HandleFunc("GET /{code}", h.fetch)

	fmt.Println("shorty listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
