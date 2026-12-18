package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func BuatToken(userID int, email string) (string, error) {
	rahasia := os.Getenv("JWT_SECRET")
	if rahasia == "" {
		return "", errors.New("kunci jwt tidak ditemukan")
	}

	klaim := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)

	hasilToken, err := token.SignedString([]byte(rahasia))
	if err != nil {
		return "", err
	}

	return hasilToken, nil
}

func CekToken(teksToken string) (int, error) {
	rahasia := os.Getenv("JWT_SECRET")
	if rahasia == "" {
		return 0, errors.New("kunci jwt tidak ditemukan")
	}

	token, err := jwt.Parse(
		teksToken,
		func(t *jwt.Token) (interface{}, error) {
			_, cocok := t.Method.(*jwt.SigningMethodHMAC)
			if !cocok {
				return nil, errors.New("metode tanda tangan token tidak valid")
			}

			return []byte(rahasia), nil
		},
	)
	if err != nil {
		return 0, err
	}

	klaim, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return 0, errors.New("token tidak valid")
	}

	nilaiID, ada := klaim["user_id"].(float64)
	if !ada {
		return 0, errors.New("user_id tidak ditemukan di token")
	}

	return int(nilaiID), nil
}