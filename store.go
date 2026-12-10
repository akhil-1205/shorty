package main

type Store struct {
	links map[string]string
}

func NewStore() *Store {
	links := make(map[string]string)

	store := Store{
		links: links,
	}

	return &store
}

// unsafe if another goroutine is writing too
func (s *Store) Save(code, url string) {
	s.links[code] = url
}

// unsafe if another goroutine is writing
func (s *Store) Get(code string) (string, bool) {
	url, ok := s.links[code]
	return url, ok
}
