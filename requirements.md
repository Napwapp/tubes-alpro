# Sistem Penjulan Tiket Wisata
Aplikasi terminal based.

## Tech Stack:
- Go native

## Features
UI main Menu
1. Masuk.
Informasi Akun:
- Username: ... Role: `Pengunjung` atau `Admin` (hanya ada ketika sudah login dan menu Masuk pun tidak ditampilkan jika sudah login)

Informasi Tiket:
- Tiket tersedia: ... (ini langsung ditampilkan)
- Harga weekdays dan weekend: harga weekdays = 20.000 harga weekends (Sabtu, Minggu) = 30.000
- Harga Hari ini: ... (Local time)

2. Daftar Akun (hilang juga ketika sudah login)

3. Pesan Tiket
(Yang tidak ada nomornya langsung tampil dihalaman kecuali user information itu hanya ketika dia sudah login) Dan karna menu 1. dihilangkan juga saat user sudah login jadi menu nomor 2. di rubah jadi menu nomor 1. Menu ini tidak muncul jika user login role nya admin

### Flow Login:
1. Masuk 
ada header "Login" dan subjudul "Ketik 0 pada username untuk kembali ke menu utama"
-> Input Username dan Password 
-> Validasi input, cocokkan username dan password (kalau tidak ada username dilist data -> "Akun tidak ditemukan, pastikan username atau password yang anda masukkan benar.", kalau password salah "Password yang anda masukkan salah")
-> Berhasil Masuk
-> redirect ke menu utama 
-> Pesan "Selamat anda berhasil login!"

2. Daftar Akun
Header "Daftar Akun" dan subjudul yang sama dengan Login.
-> Input username, password
-> Redirect ke halaman login dengan pesan "Akun anda telah tedaftar, sekarang anda bisa login"

### Flow Pesan tiket
Pilih menu `4. Pesan tiket`
-> Halaman pesan tiket. Terdiri dari:
- Informasi tiket

- Input:
Umur: ...
- 0-17 (termasuk 17) tahun masuk ke kategori "Anak-anak"
- 18+ masuk ke kategori "Dewasa

Hari:
inputnya 1-7
1. Senin
2. Selasa
3. Rabu
4. Kamis
5. Jumat
6. Sabtu
7. Minggu
dengan tampilan optionnya.

Jumlah tiket: ...

Catatan: ini diulang sampai tiket habis atau ketika ketik 'selesai' di input umur (karna dia input pertama)

-> Output
1. Bukti transaksi:
- Transaksi ke-`i`
- informasi transaksi seperti invoice biasanya (tiket yang dibeli harga nya, dsb.)
- Sisa tiket
- Total

-> Output ini keluar setiap iterasi pesan tiket.


### Menu khusus admin
Main menu:
1. Daftar Pengguna
-> Masuk ke laman daftar pengguna (tabel), ada fitur searching dan sorting (A-Z, Z-A). default sorting A-Z
-> Menu dihalaman daftar pengguna:
- Cari Pengguna (berdasarkan username): ...
- untuk mengurutkan ke A-Z atau Z-A

Gunakan metode `binary-search` untuk searchingnya dan `insertion sort` untuk sortingnya. atau bila ada metode yang lebih baik untuk case sistem ini bisa kasih tau dulu
0. Kembali, -> kembali ke menu awal

2. Daftar Transaksi
-> Masuk ke laman daftar transaksi
list dalam tabel, searching, sorting.
-> Menu dihalaman daftar transaksi:
- Cari pembeli (berdasarkan username juga)
- untk sorting

Sorting nya ada: ascending dan descending (tanggal transaksi), ascending dan descending (total transaksi). default sorting transaksi terbaru ke terlama (desc). Searching nya mungkin binary search juga.
0. Kembali, -> kembali ke menu awal

3. Tambah stok tiket:... (input biasa saja pake scan)

### Catatan
- Data data yang dimasukkan disimpan di dalam local storage menggunakan array (apakah bisa)? tidak menggunakan database.
- Semuanya `terminal based`. Namun ui terminal nya harus mudah dibaca. tidak harus responsif fixed pun gak papa asalkan rapih dan mudah dibaca
- Implementasikan pemrograman modular. Setiap bagian-bagian kecil nya di buat dalam file go terpisah dan digunakan di `main.go`