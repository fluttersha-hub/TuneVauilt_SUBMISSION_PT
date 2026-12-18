package repository

import (
	"database/sql"

	"tunevault/src/model"
)

type ArtisRepo struct {
	DB *sql.DB
}

func (r *ArtisRepo) TambahArtis(
	userID int,
	data model.PermintaanArtis,
) (*model.Artis, error) {
	query := "INSERT INTO artists (user_id, name, genre, country) VALUES (?, ?, ?, ?)"

	hasil, err := r.DB.Exec(
		query,
		userID,
		data.Name,
		data.Genre,
		data.Country,
	)
	if err != nil {
		return nil, err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return nil, err
	}

	var artis model.Artis

	queryAmbil := `
		SELECT id, user_id, name, COALESCE(genre, ''), COALESCE(country, ''), created_at
		FROM artists
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, idBaru).Scan(
		&artis.ID,
		&artis.UserID,
		&artis.Name,
		&artis.Genre,
		&artis.Country,
		&artis.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &artis, nil
}

func (r *ArtisRepo) SemuaArtis(userID int) ([]model.Artis, error) {
	query := `
		SELECT id, user_id, name, COALESCE(genre, ''), COALESCE(country, ''), created_at
		FROM artists
		WHERE user_id = ?
		ORDER BY id ASC
	`

	baris, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer baris.Close()

	daftar := []model.Artis{}

	for baris.Next() {
		var artis model.Artis

		err := baris.Scan(
			&artis.ID,
			&artis.UserID,
			&artis.Name,
			&artis.Genre,
			&artis.Country,
			&artis.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		daftar = append(daftar, artis)
	}

	if err := baris.Err(); err != nil {
		return nil, err
	}

	return daftar, nil
}

func (r *ArtisRepo) UbahArtis(
	id int,
	userID int,
	data model.PermintaanArtis,
) (*model.Artis, error) {
	var idAda int

	queryCek := "SELECT id FROM artists WHERE id = ? AND user_id = ?"
	err := r.DB.QueryRow(queryCek, id, userID).Scan(&idAda)
	if err != nil {
		return nil, err
	}

	queryUbah := `
		UPDATE artists
		SET name = ?, genre = ?, country = ?
		WHERE id = ? AND user_id = ?
	`
	_, err = r.DB.Exec(
		queryUbah,
		data.Name,
		data.Genre,
		data.Country,
		id,
		userID,
	)
	if err != nil {
		return nil, err
	}

	var artis model.Artis

	queryAmbil := `
		SELECT id, user_id, name, COALESCE(genre, ''), COALESCE(country, ''), created_at
		FROM artists
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, id).Scan(
		&artis.ID,
		&artis.UserID,
		&artis.Name,
		&artis.Genre,
		&artis.Country,
		&artis.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &artis, nil
}

func (r *ArtisRepo) HapusArtis(id int, userID int) error {
	query := "DELETE FROM artists WHERE id = ? AND user_id = ?"

	hasil, err := r.DB.Exec(query, id, userID)
	if err != nil {
		return err
	}

	terpengaruh, err := hasil.RowsAffected()
	if err != nil {
		return err
	}

	if terpengaruh == 0 {
		return sql.ErrNoRows
	}

	return nil
}