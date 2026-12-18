package model

import "time"

type Lagu struct {
	ID        int       `json:"id"`
	AlbumID   int       `json:"album_id"`
	Title     string    `json:"title"`
	Duration  string    `json:"duration"`
	Rating    int       `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
}

type PermintaanLagu struct {
	AlbumID  int    `json:"album_id"`
	Title    string `json:"title"`
	Duration string `json:"duration"`
	Rating   int    `json:"rating"`
}