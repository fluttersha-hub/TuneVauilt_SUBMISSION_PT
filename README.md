# TuneVault

TuneVault adalah backend REST API sederhana berbasis Golang untuk mengelola koleksi musik pribadi secara berantai, mulai dari daftar artis, album, lagu, hingga catatan atau kutipan lirik favorit. Seluruh data tersimpan di MySQL dan diamankan menggunakan autentikasi JSON Web Token (JWT) sehingga setiap pengguna hanya dapat mengelola koleksinya sendiri.

## Teknologi yang Digunakan

* **Bahasa:** Golang

* **Router:** Chi (`go-chi/chi/v5`)

* **Database:** MySQL

* **Autentikasi:** JWT (`golang-jwt/jwt/v5`) dan `bcrypt`

* **Pengujian:** Postman

## Struktur Singkat Proyek

* `database/` — Berisi file `tunevault.sql` untuk membuat database dan 5 tabel berelasi (`users`, `artists`, `albums`, `songs`, `song_notes`).

* `postman/` — Berisi file Collection dan Environment siap impor untuk pengujian API di Postman.

* `src/` — Berisi seluruh logika aplikasi yang dipisahkan ke dalam `config`, `model`, `repository`, `service`, `handler`, `middleware`, `routes`, dan `utils`.

* `main.go` — Titik masuk utama untuk menghubungkan database, seluruh modul, dan menjalankan server.

## Cara Menjalankan Proyek

1. **Siapkan Database MySQL**
   Nyalakan layanan MySQL lokal (misalnya melalui Laragon atau XAMPP), lalu impor file `database/tunevault.sql` ke MySQL agar database `tunevault` beserta kelima tabelnya otomatis terbuat.

2. **Sesuaikan File `.env`**
   Buat atau sesuaikan file `.env` di folder utama proyek dengan kredensial MySQL dan kunci rahasia Anda sendiri:

   ```
   PORT_SERVER=8080
   HOST_DB=127.0.0.1
   PORT_DB=3306
   USER_DB=username_mysql_anda
   SANDI_DB=password_mysql_anda
   NAMA_DB=tunevault
   JWT_SECRET=isi_dengan_kunci_rahasia_anda
   ```

3. **Unduh Dependensi dan Jalankan Server**
   Buka terminal di dalam folder proyek `tunevault`, lalu jalankan:

   ```
   go mod tidy
   go run main.go
   ```

   Server akan berjalan pada port yang diatur di `PORT_SERVER` (bawaan: `http://localhost:8080`).

## Cara Menggunakan & Menguji di Postman

1. Buka aplikasi Postman, lalu klik **Import** dan masukkan kedua file yang ada di dalam folder `postman/` (`tunevault_collection.json` dan `tunevault_environment.json`).

2. Pilih environment **TuneVault** di pojok kanan atas Postman.

3. Jalankan request **Register** di folder `01. Auth` untuk membuat akun baru.

4. Jalankan request **Login** untuk masuk. Token JWT akan otomatis tersimpan ke variabel environment `{{token}}`.

5. Jalankan seluruh endpoint CRUD secara berurutan pada folder `02. Artists`, `03. Albums`, `04. Songs`, dan `05. Song Notes`.