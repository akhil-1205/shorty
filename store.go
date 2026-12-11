package main

import (
    "context"

    "github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {

	store := Store{
		pool: pool,
	}

	return &store
}

func (s *Store) Save(code, url string) error {
    query := `
        INSERT INTO links (code, url)
        VALUES ($1, $2)
    `

    _, err := s.pool.Exec(context.Background(), query, code, url)

    return err
}

func (s *Store) Get(code string) (string, bool) {
    query := `
        SELECT url
        FROM links
        WHERE code = $1
    `

    var url string

    err := s.pool.QueryRow(context.Background(), query, code).Scan(&url)
    if err != nil {
        return "", false
    }

    return url, true
}