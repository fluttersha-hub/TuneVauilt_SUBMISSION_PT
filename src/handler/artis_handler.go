package handler

import (
	"encoding/json"
	"net/http"

	"tunevault/src/middleware"
	"tunevault/src/model"
	"tunevault/src/service"
	"tunevault/src/utils"
)

type ArtisHandler struct {
	Service *service.ArtisService
}

func (h *ArtisHandler) TambahArtis(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.AmbilPengguna(r)
	if !ok {
		utils.KirimGagal(
			w,
			http.StatusUnauthorized,
			"Pengguna tidak terotorisasi",
		)
		return
	}

	var permintaan model.PermintaanArtis

	err := json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	artis, err := h.Service.TambahArtis(userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusCreated,
		"Artis berhasil ditambahkan",
		artis,
	)
}

func (h *ArtisHandler) SemuaArtis(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.AmbilPengguna(r)
	if !ok {
		utils.KirimGagal(
			w,
			http.StatusUnauthorized,
			"Pengguna tidak terotorisasi",
		)
		return
	}

	daftar, err := h.Service.SemuaArtis(userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Daftar artis berhasil diambil",
		daftar,
	)
}

func (h *ArtisHandler) UbahArtis(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.AmbilPengguna(r)
	if !ok {
		utils.KirimGagal(
			w,
			http.StatusUnauthorized,
			"Pengguna tidak terotorisasi",
		)
		return
	}

	id, err := bacaAngka(r, "id")
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Parameter ID artis tidak valid",
		)
		return
	}

	var permintaan model.PermintaanArtis

	err = json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	artis, err := h.Service.UbahArtis(id, userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Artis berhasil diperbarui",
		artis,
	)
}

func (h *ArtisHandler) HapusArtis(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.AmbilPengguna(r)
	if !ok {
		utils.KirimGagal(
			w,
			http.StatusUnauthorized,
			"Pengguna tidak terotorisasi",
		)
		return
	}

	id, err := bacaAngka(r, "id")
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Parameter ID artis tidak valid",
		)
		return
	}

	err = h.Service.HapusArtis(id, userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Artis berhasil dihapus",
		nil,
	)
}