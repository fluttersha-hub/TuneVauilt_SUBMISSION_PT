package service

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"tunevault/src/model"
	"tunevault/src/repository"
)

type ArtisService struct {
	Repo *repository.ArtisRepo
}

func (s *ArtisService) TambahArtis(
	userID int,
	data model.PermintaanArtis,
) (*model.Artis, error) {
	data.Name = strings.TrimSpace(data.Name)
	data.Genre = strings.TrimSpace(data.Genre)
	data.Country = strings.TrimSpace(data.Country)

	if data.Name == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"Nama artis wajib diisi",
		)
	}

	return s.Repo.TambahArtis(userID, data)
}

func (s *ArtisService) SemuaArtis(userID int) ([]model.Artis, error) {
	return s.Repo.SemuaArtis(userID)
}

func (s *ArtisService) UbahArtis(
	id int,
	userID int,
	data model.PermintaanArtis,
) (*model.Artis, error) {
	data.Name = strings.TrimSpace(data.Name)
	data.Genre = strings.TrimSpace(data.Genre)
	data.Country = strings.TrimSpace(data.Country)

	if data.Name == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"Nama artis wajib diisi",
		)
	}

	artis, err := s.Repo.UbahArtis(id, userID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Artis tidak ditemukan",
			)
		}

		return nil, err
	}

	return artis, nil
}

func (s *ArtisService) HapusArtis(id int, userID int) error {
	err := s.Repo.HapusArtis(id, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return buatGalat(
				http.StatusNotFound,
				"Artis tidak ditemukan",
			)
		}

		return err
	}

	return nil
}