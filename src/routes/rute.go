package routes

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"

	"tunevault/src/handler"
	"tunevault/src/middleware"
	"tunevault/src/repository"
	"tunevault/src/service"
)

func AturRute(db *sql.DB) http.Handler {
	penggunaRepo := &repository.PenggunaRepo{DB: db}
	artisRepo := &repository.ArtisRepo{DB: db}
	albumRepo := &repository.AlbumRepo{DB: db}
	laguRepo := &repository.LaguRepo{DB: db}
	catatanRepo := &repository.CatatanRepo{DB: db}

	autentikasiService := &service.AutentikasiService{Repo: penggunaRepo}
	artisService := &service.ArtisService{Repo: artisRepo}
	albumService := &service.AlbumService{Repo: albumRepo}
	laguService := &service.LaguService{Repo: laguRepo}
	catatanService := &service.CatatanService{Repo: catatanRepo}

	autentikasiHandler := &handler.AutentikasiHandler{Service: autentikasiService}
	artisHandler := &handler.ArtisHandler{Service: artisService}
	albumHandler := &handler.AlbumHandler{Service: albumService}
	laguHandler := &handler.LaguHandler{Service: laguService}
	catatanHandler := &handler.CatatanHandler{Service: catatanService}

	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Post("/register", autentikasiHandler.DaftarAkun)
		r.Post("/login", autentikasiHandler.MasukAkun)

		r.Group(func(r chi.Router) {
			r.Use(middleware.CekOtorisasi)

			r.Post("/artists", artisHandler.TambahArtis)
			r.Get("/artists", artisHandler.SemuaArtis)
			r.Put("/artists/{id}", artisHandler.UbahArtis)
			r.Delete("/artists/{id}", artisHandler.HapusArtis)

			r.Post("/albums", albumHandler.TambahAlbum)
			r.Get("/artists/{artist_id}/albums", albumHandler.SemuaAlbum)
			r.Put("/albums/{id}", albumHandler.UbahAlbum)
			r.Delete("/albums/{id}", albumHandler.HapusAlbum)

			r.Post("/songs", laguHandler.TambahLagu)
			r.Get("/albums/{album_id}/songs", laguHandler.SemuaLagu)
			r.Put("/songs/{id}", laguHandler.UbahLagu)
			r.Delete("/songs/{id}", laguHandler.HapusLagu)

			r.Post("/song-notes", catatanHandler.TambahCatatan)
			r.Get("/songs/{song_id}/notes", catatanHandler.SemuaCatatan)
			r.Put("/song-notes/{id}", catatanHandler.UbahCatatan)
			r.Delete("/song-notes/{id}", catatanHandler.HapusCatatan)
		})
	})

	return r
}