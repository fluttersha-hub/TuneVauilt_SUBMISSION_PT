package service

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"tunevault/src/model"
	"tunevault/src/repository"
	"tunevault/src/utils"
)

type GalatLayanan struct {
	Kode  int
	Pesan string
}

func (g *GalatLayanan) Error() string {
	return g.Pesan
}

func buatGalat(kode int, pesan string) error {
	return &GalatLayanan{
		Kode:  kode,
		Pesan: pesan,
	}
}

type AutentikasiService struct {
	Repo *repository.PenggunaRepo
}

func (s *AutentikasiService) DaftarAkun(
	data model.PermintaanDaftar,
) (*model.Pengguna, error) {
	nama := strings.TrimSpace(data.Name)
	email := strings.TrimSpace(data.Email)

	if nama == "" || email == "" || data.Password == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"Nama, email, dan password wajib diisi",
		)
	}

	ada, err := s.Repo.CariEmail(email)
	if err != nil {
		return nil, err
	}

	if ada {
		return nil, buatGalat(
			http.StatusConflict,
			"Email sudah terdaftar",
		)
	}

	sandiAcak, err := utils.AcakSandi(data.Password)
	if err != nil {
		return nil, err
	}

	pengguna, err := s.Repo.DaftarAkun(nama, email, sandiAcak)
	if err != nil {
		return nil, err
	}

	return pengguna, nil
}

func (s *AutentikasiService) MasukAkun(
	data model.PermintaanMasuk,
) (*model.HasilMasuk, error) {
	email := strings.TrimSpace(data.Email)

	if email == "" || data.Password == "" {
		return nil, buatGalat(
			http.StatusBadRequest,
			"Email dan password wajib diisi",
		)
	}

	pengguna, err := s.Repo.MasukAkun(email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, buatGalat(
				http.StatusUnauthorized,
				"Email atau password salah",
			)
		}

		return nil, err
	}

	cocok := utils.CocokSandi(pengguna.Password, data.Password)
	if !cocok {
		return nil, buatGalat(
			http.StatusUnauthorized,
			"Email atau password salah",
		)
	}

	token, err := utils.BuatToken(pengguna.ID, pengguna.Email)
	if err != nil {
		return nil, err
	}

	hasil := &model.HasilMasuk{
		Token: token,
		User:  *pengguna,
	}

	return hasil, nil
}