package model

import "time"

type CatatanLagu struct {
	ID           int       `json:"id"`
	SongID       int       `json:"song_id"`
	LyricQuote   string    `json:"lyric_quote"`
	PersonalNote string    `json:"personal_note"`
	Mood         string    `json:"mood"`
	CreatedAt    time.Time `json:"created_at"`
}

type PermintaanCatatan struct {
	SongID       int    `json:"song_id"`
	LyricQuote   string `json:"lyric_quote"`
	PersonalNote string `json:"personal_note"`
	Mood         string `json:"mood"`
}