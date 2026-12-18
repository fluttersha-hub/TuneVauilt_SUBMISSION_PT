package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"tunevault/src/model"
	"tunevault/src/service"
	"tunevault/src/utils"
)

func kirimGalat(w http.ResponseWriter, err error) {
	var galat *service.GalatLayanan
	if errors.As(err, &galat) {
		utils.KirimGagal(w, galat.Kode, galat.Pesan)
		return
	}

	utils.KirimGagal(
		w,
		http.StatusInternalServerError,
		"Terjadi kesalahan pada server",
	)
}

func bacaAngka(r *http.Request, kunci string) (int, error) {
	teks := chi.URLParam(r, kunci)
	angka, err := strconv.Atoi(teks)
	if err != nil || angka <= 0 {
		return 0, errors.New("id tidak valid")
	}

	return angka, nil
}

type AutentikasiHandler struct {
	Service *service.AutentikasiService
}

func (h *AutentikasiHandler) DaftarAkun(
	w http.ResponseWriter,
	r *http.Request,
) {
	var permintaan model.PermintaanDaftar

	err := json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	pengguna, err := h.Service.DaftarAkun(permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusCreated,
		"Akun berhasil didaftarkan",
		pengguna,
	)
}

func (h *AutentikasiHandler) MasukAkun(
	w http.ResponseWriter,
	r *http.Request,
) {
	var permintaan model.PermintaanMasuk

	err := json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	hasil, err := h.Service.MasukAkun(permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Login berhasil",
		hasil,
	)
}