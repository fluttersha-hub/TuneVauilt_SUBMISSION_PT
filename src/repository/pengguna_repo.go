package repository

import (
	"database/sql"

	"tunevault/src/model"
)

type PenggunaRepo struct {
	DB *sql.DB
}

func (r *PenggunaRepo) CariEmail(email string) (bool, error) {
	var jumlah int

	query := "SELECT COUNT(*) FROM users WHERE email = ?"
	err := r.DB.QueryRow(query, email).Scan(&jumlah)
	if err != nil {
		return false, err
	}

	return jumlah > 0, nil
}

func (r *PenggunaRepo) DaftarAkun(
	nama string,
	email string,
	sandi string,
) (*model.Pengguna, error) {
	query := "INSERT INTO users (name, email, password) VALUES (?, ?, ?)"

	hasil, err := r.DB.Exec(query, nama, email, sandi)
	if err != nil {
		return nil, err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return nil, err
	}

	var pengguna model.Pengguna

	queryAmbil := "SELECT id, name, email, created_at FROM users WHERE id = ?"
	err = r.DB.QueryRow(queryAmbil, idBaru).Scan(
		&pengguna.ID,
		&pengguna.Name,
		&pengguna.Email,
		&pengguna.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &pengguna, nil
}

func (r *PenggunaRepo) MasukAkun(email string) (*model.Pengguna, error) {
	var pengguna model.Pengguna

	query := "SELECT id, name, email, password, created_at FROM users WHERE email = ?"
	err := r.DB.QueryRow(query, email).Scan(
		&pengguna.ID,
		&pengguna.Name,
		&pengguna.Email,
		&pengguna.Password,
		&pengguna.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &pengguna, nil
}