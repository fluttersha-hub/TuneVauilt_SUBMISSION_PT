package middleware

import (
	"context"
	"net/http"
	"strings"

	"tunevault/src/utils"
)

type kunciKonteks string

const kunciPengguna kunciKonteks = "user_id"

func CekOtorisasi(lanjut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headerAuth := r.Header.Get("Authorization")
		if headerAuth == "" {
			utils.KirimGagal(
				w,
				http.StatusUnauthorized,
				"Header Authorization wajib diisi",
			)
			return
		}

		bagian := strings.SplitN(headerAuth, " ", 2)
		if len(bagian) != 2 || bagian[0] != "Bearer" {
			utils.KirimGagal(
				w,
				http.StatusUnauthorized,
				"Format token harus Bearer",
			)
			return
		}

		userID, err := utils.CekToken(bagian[1])
		if err != nil {
			utils.KirimGagal(
				w,
				http.StatusUnauthorized,
				"Token tidak valid atau sudah kedaluwarsa",
			)
			return
		}

		konteksBaru := context.WithValue(
			r.Context(),
			kunciPengguna,
			userID,
		)

		lanjut.ServeHTTP(w, r.WithContext(konteksBaru))
	})
}

func AmbilPengguna(r *http.Request) (int, bool) {
	userID, ok := r.Context().Value(kunciPengguna).(int)
	return userID, ok
}