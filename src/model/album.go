package model

import "time"

type Album struct {
	ID          int       `json:"id"`
	ArtistID    int       `json:"artist_id"`
	Title       string    `json:"title"`
	ReleaseYear int       `json:"release_year"`
	ReleaseType string    `json:"release_type"`
	CreatedAt   time.Time `json:"created_at"`
}

type PermintaanAlbum struct {
	ArtistID    int    `json:"artist_id"`
	Title       string `json:"title"`
	ReleaseYear int    `json:"release_year"`
	ReleaseType string `json:"release_type"`
}