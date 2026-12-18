package handler

import (
	"encoding/json"
	"net/http"

	"tunevault/src/middleware"
	"tunevault/src/model"
	"tunevault/src/service"
	"tunevault/src/utils"
)

type AlbumHandler struct {
	Service *service.AlbumService
}

func (h *AlbumHandler) TambahAlbum(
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

	var permintaan model.PermintaanAlbum

	err := json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	album, err := h.Service.TambahAlbum(userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusCreated,
		"Album berhasil ditambahkan",
		album,
	)
}

func (h *AlbumHandler) SemuaAlbum(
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

	artistID, err := bacaAngka(r, "artist_id")
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Parameter artist_id tidak valid",
		)
		return
	}

	daftar, err := h.Service.SemuaAlbum(artistID, userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Daftar album berhasil diambil",
		daftar,
	)
}

func (h *AlbumHandler) UbahAlbum(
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
			"Parameter ID album tidak valid",
		)
		return
	}

	var permintaan model.PermintaanAlbum

	err = json.NewDecoder(r.Body).Decode(&permintaan)
	if err != nil {
		utils.KirimGagal(
			w,
			http.StatusBadRequest,
			"Format JSON tidak valid",
		)
		return
	}

	album, err := h.Service.UbahAlbum(id, userID, permintaan)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Album berhasil diperbarui",
		album,
	)
}

func (h *AlbumHandler) HapusAlbum(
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
			"Parameter ID album tidak valid",
		)
		return
	}

	err = h.Service.HapusAlbum(id, userID)
	if err != nil {
		kirimGalat(w, err)
		return
	}

	utils.KirimSukses(
		w,
		http.StatusOK,
		"Album berhasil dihapus",
		nil,
	)
}