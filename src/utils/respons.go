package utils

import (
	"encoding/json"
	"net/http"
)

type FormatRespons struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func KirimSukses(
	w http.ResponseWriter,
	kode int,
	pesan string,
	data interface{},
) {
	respons := FormatRespons{
		Status:  "success",
		Message: pesan,
		Data:    data,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(kode)
	json.NewEncoder(w).Encode(respons)
}

func KirimGagal(
	w http.ResponseWriter,
	kode int,
	pesan string,
) {
	respons := FormatRespons{
		Status:  "error",
		Message: pesan,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(kode)
	json.NewEncoder(w).Encode(respons)
}