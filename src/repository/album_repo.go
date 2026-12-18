package repository

import (
	"database/sql"

	"tunevault/src/model"
)

type AlbumRepo struct {
	DB *sql.DB
}

func (r *AlbumRepo) cekArtis(artistID int, userID int) error {
	var idAda int

	query := "SELECT id FROM artists WHERE id = ? AND user_id = ?"
	return r.DB.QueryRow(query, artistID, userID).Scan(&idAda)
}

func (r *AlbumRepo) cekAlbum(id int, userID int) error {
	var idAda int

	query := `
		SELECT albums.id
		FROM albums
		JOIN artists ON albums.artist_id = artists.id
		WHERE albums.id = ? AND artists.user_id = ?
	`
	return r.DB.QueryRow(query, id, userID).Scan(&idAda)
}

func (r *AlbumRepo) TambahAlbum(
	userID int,
	data model.PermintaanAlbum,
) (*model.Album, error) {
	err := r.cekArtis(data.ArtistID, userID)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO albums (artist_id, title, release_year, release_type)
		VALUES (?, ?, ?, ?)
	`
	hasil, err := r.DB.Exec(
		query,
		data.ArtistID,
		data.Title,
		data.ReleaseYear,
		data.ReleaseType,
	)
	if err != nil {
		return nil, err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return nil, err
	}

	var album model.Album

	queryAmbil := `
		SELECT id, artist_id, title, COALESCE(release_year, 0), COALESCE(release_type, ''), created_at
		FROM albums
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, idBaru).Scan(
		&album.ID,
		&album.ArtistID,
		&album.Title,
		&album.ReleaseYear,
		&album.ReleaseType,
		&album.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &album, nil
}

func (r *AlbumRepo) SemuaAlbum(
	artistID int,
	userID int,
) ([]model.Album, error) {
	err := r.cekArtis(artistID, userID)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, artist_id, title, COALESCE(release_year, 0), COALESCE(release_type, ''), created_at
		FROM albums
		WHERE artist_id = ?
		ORDER BY id ASC
	`

	baris, err := r.DB.Query(query, artistID)
	if err != nil {
		return nil, err
	}
	defer baris.Close()

	daftar := []model.Album{}

	for baris.Next() {
		var album model.Album

		err := baris.Scan(
			&album.ID,
			&album.ArtistID,
			&album.Title,
			&album.ReleaseYear,
			&album.ReleaseType,
			&album.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		daftar = append(daftar, album)
	}

	if err := baris.Err(); err != nil {
		return nil, err
	}

	return daftar, nil
}

func (r *AlbumRepo) UbahAlbum(
	id int,
	userID int,
	data model.PermintaanAlbum,
) (*model.Album, error) {
	err := r.cekAlbum(id, userID)
	if err != nil {
		return nil, err
	}

	err = r.cekArtis(data.ArtistID, userID)
	if err != nil {
		return nil, err
	}

	queryUbah := `
		UPDATE albums
		SET artist_id = ?, title = ?, release_year = ?, release_type = ?
		WHERE id = ?
	`
	_, err = r.DB.Exec(
		queryUbah,
		data.ArtistID,
		data.Title,
		data.ReleaseYear,
		data.ReleaseType,
		id,
	)
	if err != nil {
		return nil, err
	}

	var album model.Album

	queryAmbil := `
		SELECT id, artist_id, title, COALESCE(release_year, 0), COALESCE(release_type, ''), created_at
		FROM albums
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, id).Scan(
		&album.ID,
		&album.ArtistID,
		&album.Title,
		&album.ReleaseYear,
		&album.ReleaseType,
		&album.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &album, nil
}

func (r *AlbumRepo) HapusAlbum(id int, userID int) error {
	err := r.cekAlbum(id, userID)
	if err != nil {
		return err
	}

	query := "DELETE FROM albums WHERE id = ?"
	_, err = r.DB.Exec(query, id)

	return err
}