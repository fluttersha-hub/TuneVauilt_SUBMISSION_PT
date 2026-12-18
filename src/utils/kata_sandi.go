package utils

import "golang.org/x/crypto/bcrypt"

func AcakSandi(sandi string) (string, error) {
	hasil, err := bcrypt.GenerateFromPassword(
		[]byte(sandi),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	return string(hasil), nil
}

func CocokSandi(sandiHash string, sandiAsli string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(sandiHash),
		[]byte(sandiAsli),
	)

	return err == nil
}