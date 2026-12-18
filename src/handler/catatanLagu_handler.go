package handler

import (
	"encoding/json"
	"net/http"

	"tunevault/src/middleware"
	"tunevault/src/model"
	"tunevault/src/service"
	"tunevault/src/utils"
)

type CatatanHandler struct {
	Service *service.CatatanService
}

func (h *CatatanHandler) TambahCatatan(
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

	var permintaan model.PermintaanCatatan

	err := json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	catatan, err := h.Service.TambahCatatan(userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusCreated,
		"Catatan lagu berhasil ditambahkan",
		catatan,
	)
}

func (h *CatatanHandler) SemuaCatatan(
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

	songID, err := bacaAngka(r, "song_id")
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Parameter song_id tidak valid",
		)
		return
	}

	daftar, err := h.Service.SemuaCatatan(songID, userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Daftar catatan lagu berhasil diambil",
		daftar,
	)
}

func (h *CatatanHandler) UbahCatatan(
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
			"Parameter ID catatan tidak valid",
		)
		return
	}

	var permintaan model.PermintaanCatatan

	err = json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	catatan, err := h.Service.UbahCatatan(id, userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Catatan lagu berhasil diperbarui",
		catatan,
	)
}

func (h *CatatanHandler) HapusCatatan(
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
			"Parameter ID catatan tidak valid",
		)
		return
	}

	err = h.Service.HapusCatatan(id, userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Catatan lagu berhasil dihapus",
		nil,
	)
}