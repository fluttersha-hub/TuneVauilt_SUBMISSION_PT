package service

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"tunevault/src/model"
	"tunevault/src/repository"
)

type CatatanService struct {
	Repo *repository.CatatanRepo
}

func (s *CatatanService) TambahCatatan(
	userID int,
	data model.PermintaanCatatan,
) (*model.CatatanLagu, error) {
	data.LyricQuote = strings.TrimSpace(data.LyricQuote)
	data.PersonalNote = strings.TrimSpace(data.PersonalNote)
	data.Mood = strings.TrimSpace(data.Mood)

	if data.SongID <= 0 || data.LyricQuote == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"ID lagu dan kutipan lirik wajib diisi",
		)
	}

	catatan, err := s.Repo.TambahCatatan(userID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Lagu tidak ditemukan",
			)
		}

		return nil, err
	}

	return catatan, nil
}

func (s *CatatanService) SemuaCatatan(
	songID int,
	userID int,
) ([]model.CatatanLagu, error) {
	daftar, err := s.Repo.SemuaCatatan(songID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Lagu tidak ditemukan",
			)
		}

		return nil, err
	}

	return daftar, nil
}

func (s *CatatanService) UbahCatatan(
	id int,
	userID int,
	data model.PermintaanCatatan,
) (*model.CatatanLagu, error) {
	data.LyricQuote = strings.TrimSpace(data.LyricQuote)
	data.PersonalNote = strings.TrimSpace(data.PersonalNote)
	data.Mood = strings.TrimSpace(data.Mood)

	if data.SongID <= 0 || data.LyricQuote == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"ID lagu dan kutipan lirik wajib diisi",
		)
	}

	catatan, err := s.Repo.UbahCatatan(id, userID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Catatan atau lagu tidak ditemukan",
			)
		}

		return nil, err
	}

	return catatan, nil
}

func (s *CatatanService) HapusCatatan(id int, userID int) error {
	err := s.Repo.HapusCatatan(id, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return buatGalat(
				http.StatusNotFound,
				"Catatan lagu tidak ditemukan",
			)
		}

		return err
	}

	return nil
}