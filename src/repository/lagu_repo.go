package repository

import (
	"database/sql"

	"tunevault/src/model"
)

type LaguRepo struct {
	DB *sql.DB
}

func (r *LaguRepo) cekAlbum(albumID int, userID int) error {
	var idAda int

	query := `
		SELECT albums.id
		FROM albums
		JOIN artists ON albums.artist_id = artists.id
		WHERE albums.id = ? AND artists.user_id = ?
	`
	return r.DB.QueryRow(query, albumID, userID).Scan(&idAda)
}

func (r *LaguRepo) cekLagu(id int, userID int) error {
	var idAda int

	query := `
		SELECT songs.id
		FROM songs
		JOIN albums ON songs.album_id = albums.id
		JOIN artists ON albums.artist_id = artists.id
		WHERE songs.id = ? AND artists.user_id = ?
	`
	return r.DB.QueryRow(query, id, userID).Scan(&idAda)
}

func (r *LaguRepo) TambahLagu(
	userID int,
	data model.PermintaanLagu,
) (*model.Lagu, error) {
	err := r.cekAlbum(data.AlbumID, userID)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO songs (album_id, title, duration, rating)
		VALUES (?, ?, ?, ?)
	`
	hasil, err := r.DB.Exec(
		query,
		data.AlbumID,
		data.Title,
		data.Duration,
		data.Rating,
	)
	if err != nil {
		return nil, err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return nil, err
	}

	var lagu model.Lagu

	queryAmbil := `
		SELECT id, album_id, title, COALESCE(duration, ''), COALESCE(rating, 0), created_at
		FROM songs
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, idBaru).Scan(
		&lagu.ID,
		&lagu.AlbumID,
		&lagu.Title,
		&lagu.Duration,
		&lagu.Rating,
		&lagu.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &lagu, nil
}

func (r *LaguRepo) SemuaLagu(
	albumID int,
	userID int,
) ([]model.Lagu, error) {
	err := r.cekAlbum(albumID, userID)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, album_id, title, COALESCE(duration, ''), COALESCE(rating, 0), created_at
		FROM songs
		WHERE album_id = ?
		ORDER BY id ASC
	`

	baris, err := r.DB.Query(query, albumID)
	if err != nil {
		return nil, err
	}
	defer baris.Close()

	daftar := []model.Lagu{}

	for baris.Next() {
		var lagu model.Lagu

		err := baris.Scan(
			&lagu.ID,
			&lagu.AlbumID,
			&lagu.Title,
			&lagu.Duration,
			&lagu.Rating,
			&lagu.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		daftar = append(daftar, lagu)
	}

	if err := baris.Err(); err != nil {
		return nil, err
	}

	return daftar, nil
}

func (r *LaguRepo) UbahLagu(
	id int,
	userID int,
	data model.PermintaanLagu,
) (*model.Lagu, error) {
	err := r.cekLagu(id, userID)
	if err != nil {
		return nil, err
	}

	err = r.cekAlbum(data.AlbumID, userID)
	if err != nil {
		return nil, err
	}

	queryUbah := `
		UPDATE songs
		SET album_id = ?, title = ?, duration = ?, rating = ?
		WHERE id = ?
	`
	_, err = r.DB.Exec(
		queryUbah,
		data.AlbumID,
		data.Title,
		data.Duration,
		data.Rating,
		id,
	)
	if err != nil {
		return nil, err
	}

	var lagu model.Lagu

	queryAmbil := `
		SELECT id, album_id, title, COALESCE(duration, ''), COALESCE(rating, 0), created_at
		FROM songs
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, id).Scan(
		&lagu.ID,
		&lagu.AlbumID,
		&lagu.Title,
		&lagu.Duration,
		&lagu.Rating,
		&lagu.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &lagu, nil
}

func (r *LaguRepo) HapusLagu(id int, userID int) error {
	err := r.cekLagu(id, userID)
	if err != nil {
		return err
	}

	query := "DELETE FROM songs WHERE id = ?"
	_, err = r.DB.Exec(query, id)

	return err
}