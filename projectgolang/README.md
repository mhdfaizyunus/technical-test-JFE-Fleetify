# Simple Procurement System (Sistem Pengadaan Barang) - Golang & jQuery

Aplikasi simple Procurement System sederhana yang dibangun menggunakan **Golang** sebagai backend dan **jQuery + Bootstrap** sebagai frontend. Aplikasi ini mendukung autentikasi JWT, manajemen stok barang, data supplier, serta transaksi pembelian dengan logika ACID.

---

## Fitur Utama
- **Autentikasi JWT**: Sistem Login dan Register yang aman menggunakan JSON Web Token.
- **Inventory Management**: CRUD data barang (Items) lengkap dengan stok dan harga.
- **Supplier Management**: Kelola data pemasok barang untuk transaksi pembelian.
- **ACID Transaction**: Logika transaksi pembelian yang memastikan stok berkurang otomatis dan data konsisten.
- **Responsive UI**: Tampilan modern menggunakan Bootstrap 5 dan notifikasi interaktif dari SweetAlert2.

---

## Persiapan Lingkungan (Prerequisites)
Sebelum menjalankan aplikasi, pastikan Anda memiliki:
- **Go 1.18+** terinstal di sistem.
- **XAMPP** (atau MySQL server mandiri).
- **Windsurf / VS Code** sebagai editor kode.

---

## Instalasi

### 1. Persiapan Database
1. Jalankan MySQL melalui **XAMPP Control Panel**.
2. Masuk ke phpMyAdmin dan buat database baru bernama `pos_db`.
3. Aplikasi akan membuat tabel secara otomatis melalui fitur **AutoMigrate**.

### 2. Konfigurasi Backend
1. Buka terminal di dalam folder proyek.
2. Unduh dependensi yang diperlukan:
   go mod tidy
3. Pastikan konfigurasi database di database/db.go sudah sesuai dengan kredensial MySQL Anda.

### 3. Menjalankan Server
1. Jalankan perintah berikut di terminal:
go run main.go
2. Aplikasi akan berjalan di [port 3000.](http://localhost:3000)

### Cara Penggunaan
1. Registrasi: Daftarkan akun admin melalui Postman ke POST /register.
2. Login: Buka browser ke http://localhost:3000, Anda akan otomatis dialihkan ke halaman login.
3. Master Data: Masukkan data Supplier dan Barang di menu Inventory.
4. Transaksi: Gunakan menu Transaksi untuk mencatat pembelian barang dari supplier. Stok akan terpotong secara otomatis setelah transaksi berhasil disimpan.

### Tech Stack
1. Backend: Go, Fiber Framework, GORM, JWT-Go, Bcrypt.
2. Frontend: HTML5, Bootstrap 5, jQuery, SweetAlert2.
3. Database: MySQL.