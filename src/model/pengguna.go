package model

import "time"

type Pengguna struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type PermintaanDaftar struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type PermintaanMasuk struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type HasilMasuk struct {
	Token string   `json:"token"`
	User  Pengguna `json:"user"`
}