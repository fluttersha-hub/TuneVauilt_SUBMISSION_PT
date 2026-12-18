package model

import "time"

type Artis struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Name      string    `json:"name"`
	Genre     string    `json:"genre"`
	Country   string    `json:"country"`
	CreatedAt time.Time `json:"created_at"`
}

type PermintaanArtis struct {
	Name    string `json:"name"`
	Genre   string `json:"genre"`
	Country string `json:"country"`
}