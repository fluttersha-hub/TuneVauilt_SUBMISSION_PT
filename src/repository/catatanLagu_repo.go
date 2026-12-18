package repository

import (
	"database/sql"

	"tunevault/src/model"
)

type CatatanRepo struct {
	DB *sql.DB
}

func (r *CatatanRepo) cekLagu(songID int, userID int) error {
	var idAda int

	query := `
		SELECT songs.id
		FROM songs
		JOIN albums ON songs.album_id = albums.id
		JOIN artists ON albums.artist_id = artists.id
		WHERE songs.id = ? AND artists.user_id = ?
	`
	return r.DB.QueryRow(query, songID, userID).Scan(&idAda)
}

func (r *CatatanRepo) cekCatatan(id int, userID int) error {
	var idAda int

	query := `
		SELECT song_notes.id
		FROM song_notes
		JOIN songs ON song_notes.song_id = songs.id
		JOIN albums ON songs.album_id = albums.id
		JOIN artists ON albums.artist_id = artists.id
		WHERE song_notes.id = ? AND artists.user_id = ?
	`
	return r.DB.QueryRow(query, id, userID).Scan(&idAda)
}

func (r *CatatanRepo) TambahCatatan(
	userID int,
	data model.PermintaanCatatan,
) (*model.CatatanLagu, error) {
	err := r.cekLagu(data.SongID, userID)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO song_notes (song_id, lyric_quote, personal_note, mood)
		VALUES (?, ?, ?, ?)
	`
	hasil, err := r.DB.Exec(
		query,
		data.SongID,
		data.LyricQuote,
		data.PersonalNote,
		data.Mood,
	)
	if err != nil {
		return nil, err
	}

	idBaru, err := hasil.LastInsertId()
	if err != nil {
		return nil, err
	}

	var catatan model.CatatanLagu

	queryAmbil := `
		SELECT id, song_id, lyric_quote, COALESCE(personal_note, ''), COALESCE(mood, ''), created_at
		FROM song_notes
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, idBaru).Scan(
		&catatan.ID,
		&catatan.SongID,
		&catatan.LyricQuote,
		&catatan.PersonalNote,
		&catatan.Mood,
		&catatan.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &catatan, nil
}

func (r *CatatanRepo) SemuaCatatan(
	songID int,
	userID int,
) ([]model.CatatanLagu, error) {
	err := r.cekLagu(songID, userID)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, song_id, lyric_quote, COALESCE(personal_note, ''), COALESCE(mood, ''), created_at
		FROM song_notes
		WHERE song_id = ?
		ORDER BY id ASC
	`

	baris, err := r.DB.Query(query, songID)
	if err != nil {
		return nil, err
	}
	defer baris.Close()

	daftar := []model.CatatanLagu{}

	for baris.Next() {
		var catatan model.CatatanLagu

		err := baris.Scan(
			&catatan.ID,
			&catatan.SongID,
			&catatan.LyricQuote,
			&catatan.PersonalNote,
			&catatan.Mood,
			&catatan.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		daftar = append(daftar, catatan)
	}

	if err := baris.Err(); err != nil {
		return nil, err
	}

	return daftar, nil
}

func (r *CatatanRepo) UbahCatatan(
	id int,
	userID int,
	data model.PermintaanCatatan,
) (*model.CatatanLagu, error) {
	err := r.cekCatatan(id, userID)
	if err != nil {
		return nil, err
	}

	err = r.cekLagu(data.SongID, userID)
	if err != nil {
		return nil, err
	}

	queryUbah := `
		UPDATE song_notes
		SET song_id = ?, lyric_quote = ?, personal_note = ?, mood = ?
		WHERE id = ?
	`
	_, err = r.DB.Exec(
		queryUbah,
		data.SongID,
		data.LyricQuote,
		data.PersonalNote,
		data.Mood,
		id,
	)
	if err != nil {
		return nil, err
	}

	var catatan model.CatatanLagu

	queryAmbil := `
		SELECT id, song_id, lyric_quote, COALESCE(personal_note, ''), COALESCE(mood, ''), created_at
		FROM song_notes
		WHERE id = ?
	`
	err = r.DB.QueryRow(queryAmbil, id).Scan(
		&catatan.ID,
		&catatan.SongID,
		&catatan.LyricQuote,
		&catatan.PersonalNote,
		&catatan.Mood,
		&catatan.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &catatan, nil
}

func (r *CatatanRepo) HapusCatatan(id int, userID int) error {
	err := r.cekCatatan(id, userID)
	if err != nil {
		return err
	}

	query := "DELETE FROM song_notes WHERE id = ?"
	_, err = r.DB.Exec(query, id)

	return err
}