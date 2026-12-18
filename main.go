package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"tunevault/src/config"
	"tunevault/src/routes"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment sistem")
	}

	db, err := config.BukaKoneksi()
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}
	defer db.Close()

	port := os.Getenv("PORT_SERVER")
	if port == "" {
		port = "8080"
	}

	rute := routes.AturRute(db)

	alamat := fmt.Sprintf(":%s", port)
	log.Printf("Server tunevault berjalan di http://localhost%s", alamat)

	err = http.ListenAndServe(alamat, rute)
	if err != nil {
		log.Fatalf("Server berhenti karena error: %v", err)
	}
}