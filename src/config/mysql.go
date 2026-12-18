package config

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func BukaKoneksi() (*sql.DB, error) {
	host := os.Getenv("HOST_DB")
	port := os.Getenv("PORT_DB")
	user := os.Getenv("USER_DB")
	sandi := os.Getenv("SANDI_DB")
	nama := os.Getenv("NAMA_DB")

	alamat := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		user,
		sandi,
		host,
		port,
		nama,
	)

	db, err := sql.Open("mysql", alamat)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}