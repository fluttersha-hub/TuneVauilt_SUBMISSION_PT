package service

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"tunevault/src/model"
	"tunevault/src/repository"
)

type AlbumService struct {
	Repo *repository.AlbumRepo
}

func (s *AlbumService) TambahAlbum(
	userID int,
	data model.PermintaanAlbum,
) (*model.Album, error) {
	data.Title = strings.TrimSpace(data.Title)
	data.ReleaseType = strings.TrimSpace(data.ReleaseType)

	if data.ArtistID <= 0 || data.Title == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"ID artis dan judul album wajib diisi",
		)
	}

	album, err := s.Repo.TambahAlbum(userID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Artis tidak ditemukan",
			)
		}

		return nil, err
	}

	return album, nil
}

func (s *AlbumService) SemuaAlbum(
	artistID int,
	userID int,
) ([]model.Album, error) {
	daftar, err := s.Repo.SemuaAlbum(artistID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Artis tidak ditemukan",
			)
		}

		return nil, err
	}

	return daftar, nil
}

func (s *AlbumService) UbahAlbum(
	id int,
	userID int,
	data model.PermintaanAlbum,
) (*model.Album, error) {
	data.Title = strings.TrimSpace(data.Title)
	data.ReleaseType = strings.TrimSpace(data.ReleaseType)

	if data.ArtistID <= 0 || data.Title == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"ID artis dan judul album wajib diisi",
		)
	}

	album, err := s.Repo.UbahAlbum(id, userID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusNotFound,
				"Album atau artis tidak ditemukan",
			)
		}

		return nil, err
	}

	return album, nil
}

func (s *AlbumService) HapusAlbum(id int, userID int) error {
	err := s.Repo.HapusAlbum(id, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return buatGalat(
				http.StatusNotFound,
				"Album tidak ditemukan",
			)
		}

		return err
	}

	return nil
}