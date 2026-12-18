package service

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"tunevault/src/model"
	"tunevault/src/repository"
)

type LaguService struct {
	Repo *repository.LaguRepo
}

func (s *LaguService) TambahLagu(
	userID int,
	data model.PermintaanLagu,
) (*model.Lagu, error) {
	data.Title = strings.TrimSpace(data.Title)
	data.Duration = strings.TrimSpace(data.Duration)

	if data.AlbumID <= 0 || data.Title == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"ID album dan judul lagu wajib diisi",
		)
	}

	if data.Rating < 0 || data.Rating > 5 {
		return nil, buatGalat(
			http.StatusBadRequest,
			"Rating harus di antara 0 sampai 5",
		)
	}

	lagu, err := s.Repo.TambahLagu(userID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Album tidak ditemukan",
			)
		}

		return nil, err
	}

	return lagu, nil
}

func (s *LaguService) SemuaLagu(
	albumID int,
	userID int,
) ([]model.Lagu, error) {
	daftar, err := s.Repo.SemuaLagu(albumID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Album tidak ditemukan",
			)
		}

		return nil, err
	}

	return daftar, nil
}

func (s *LaguService) UbahLagu(
	id int,
	userID int,
	data model.PermintaanLagu,
) (*model.Lagu, error) {
	data.Title = strings.TrimSpace(data.Title)
	data.Duration = strings.TrimSpace(data.Duration)

	if data.AlbumID <= 0 || data.Title == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"ID album dan judul lagu wajib diisi",
		)
	}

	if data.Rating < 0 || data.Rating > 5 {
		return nil, buatGalat(
			http.StatusBadRequest,
			"Rating harus di antara 0 sampai 5",
		)
	}

	lagu, err := s.Repo.UbahLagu(id, userID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Lagu atau album tidak ditemukan",
			)
		}

		return nil, err
	}

	return lagu, nil
}

func (s *LaguService) HapusLagu(id int, userID int) error {
	err := s.Repo.HapusLagu(id, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return buatGalat(
				http.StatusNotFound,
				"Lagu tidak ditemukan",
			)
		}

		return err
	}

	return nil
}