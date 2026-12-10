package main

// Stage 1: tests.
//
// TODO:
//   - Use net/http/httptest to test handlers without starting a real server.
//   - Test POST /shorten then GET /{code} returns a 302 to the original URL.
//   - Test an unknown code returns 404.
//   - Concurrency test: send 100 requests from 100 goroutines and check nothing crashes.
//     Run it with: go test -race
