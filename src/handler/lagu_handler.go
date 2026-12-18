package handler

import (
	"encoding/json"
	"net/http"

	"tunevault/src/middleware"
	"tunevault/src/model"
	"tunevault/src/service"
	"tunevault/src/utils"
)

type LaguHandler struct {
	Service *service.LaguService
}

func (h *LaguHandler) TambahLagu(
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

	var permintaan model.PermintaanLagu

	err := json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	lagu, err := h.Service.TambahLagu(userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusCreated,
		"Lagu berhasil ditambahkan",
		lagu,
	)
}

func (h *LaguHandler) SemuaLagu(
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

	albumID, err := bacaAngka(r, "album_id")
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Parameter album_id tidak valid",
		)
		return
	}

	daftar, err := h.Service.SemuaLagu(albumID, userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Daftar lagu berhasil diambil",
		daftar,
	)
}

func (h *LaguHandler) UbahLagu(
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
			"Parameter ID lagu tidak valid",
		)
		return
	}

	var permintaan model.PermintaanLagu

	err = json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	lagu, err := h.Service.UbahLagu(id, userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Lagu berhasil diperbarui",
		lagu,
	)
}

func (h *LaguHandler) HapusLagu(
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
			"Parameter ID lagu tidak valid",
		)
		return
	}

	err = h.Service.HapusLagu(id, userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Lagu berhasil dihapus",
		nil,
	)
}