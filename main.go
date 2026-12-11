package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	
	pool, err := NewDBPool()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	store := NewStore(pool)
	h := NewHandler(store)

	http.HandleFunc("POST /shorten", h.shorten)
	http.HandleFunc("GET /{code}", h.fetch)

	fmt.Println("shorty listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
