# Sistem Penjualan Tiket Wisata (Terminal App)

Aplikasi kasir dan pemesanan tiket wisata berbasis **terminal (CLI)** yang ditulis menggunakan bahasa pemrograman **Go** murni (*standard library*, tanpa library eksternal). Aplikasi ini dirancang secara **modular**, artinya kode dipecah ke beberapa file `.go` terpisah sesuai tugasnya masing-masing agar mudah dibaca, dipelajari, dan dirawat.

---

## Daftar Isi
1. [Gambaran Umum Aplikasi](#1-gambaran-umum-aplikasi)
2. [Cara Menjalankan Aplikasi](#2-cara-menjalankan-aplikasi)
3. [Struktur Direktori & Ringkasan File](#3-struktur-direktori--ringkasan-file)
4. [Alur Jalan Program (Dari Awal Sampai Selesai)](#4-alur-jalan-program-dari-awal-sampai-selesai)
5. [Penjelasan Detail Setiap File & Fungsi](#5-penjelasan-detail-setiap-file--fungsi)
   - [`main.go` — Titik Awal Program](#a-maingo--titik-awal-program)
   - [`types.go` — Cetakan Data & Aturan Tetap](#b-typesgo--cetakan-data--aturan-tetap)
   - [`main-menu.go` — Pengatur Menu Utama](#c-main-menugo--pengatur-menu-utama)
   - [`auth.go` — Masuk (Login) & Daftar Akun](#d-authgo--masuk-login--daftar-akun)
   - [`pesan-tiket.go` — Pemesanan Tiket & Bukti Transaksi](#e-pesan-tiketgo--pemesanan-tiket--bukti-transaksi)
   - [`admin.go` — Halaman Khusus Admin, Pencarian & Pengurutan](#f-admingo--halaman-khusus-admin-pencarian--pengurutan)
   - [`storage.go` — Penyimpanan Data ke File JSON](#g-storagego--penyimpanan-data-ke-file-json)
   - [`ui_helper.go` — Alat Bantu Tampilan Terminal & Input](#h-ui_helpergo--alat-bantu-tampilan-terminal--input)
   - [File Pendukung Lainnya](#i-file-pendukung-lainnya)

---

## 1. Gambaran Umum Aplikasi

Program ini merupakan sistem penjualan tiket tempat wisata yang dioperasikan melalui terminal (terminal-based). Ada **3 role pengguna** dengan tampilan menu yang berbeda:

1. **Tamu (Belum Login)**
   - Bisa melihat stok tiket yang tersedia dan daftar harga (Weekdays Rp 20.000, Weekends Rp 30.000, serta harga hari ini berdasarkan jam komputer).
   - Bisa memilih **Masuk**, **Daftar Akun**, atau **Pesan Tiket** (jika belum login, menu Pesan Tiket akan meminta pengguna untuk login terlebih dahulu).
2. **Pengunjung (Sudah Login sebagai Pembeli)**
   - Menu **Masuk** dan **Daftar Akun** otomatis hilang.
   - Informasi akun (`Username` dan `Role`) tampil di atas menu.
   - Bisa memesan tiket berulang kali hingga mengetik `selesai` atau stok tiket habis, lalu mendapatkan **Bukti Transaksi** di layar.
3. **Admin (Pengelola)**
   - Menu **Pesan Tiket** tidak ditampilkan bagi Admin.
   - Mendapat menu khusus:
     - **Daftar Pengguna**: melihat tabel akun terdaftar, mencari username (pencarian awalan/prefix), serta mengurutkan A–Z atau Z–A.
     - **Daftar Transaksi**: melihat riwayat pembelian dalam tabel, mencari pembeli berdasarkan awalan username, dan mengurutkan berdasarkan tanggal maupun total bayar.
     - **Tambah Stok Tiket**: menambah jumlah tiket yang tersedia untuk dijual.

---

## 2. Cara Menjalankan Aplikasi

### Prasyarat
- **Go** sudah terpasang di komputer (proyek ini menggunakan konfigurasi `go 1.27.1` pada `go.mod`, dan hanya memakai pustaka standar Go).

### Langkah Menjalankan
1. Buka terminal (PowerShell / Command Prompt / Terminal) di folder proyek `tubes-alpro`.
2. Jalankan perintah berikut:
   ```bash
   go run .
   ```
   *(Catatan: Gunakan `go run .` agar seluruh file `.go` dalam `package main` ikut dijalankan bersama-sama, bukan hanya `go run main.go`.)*

3. Untuk membuat file aplikasi siap jalan (`.exe` di Windows):
   ```bash
   go build -o tubes-alpro.exe .
   ```

### Akun Bawaan (Default)
Saat aplikasi pertama kali dijalankan, `buatDataAwal()` di [main.go](file:///d:/alpro/tubes-alpro/main.go) menyediakan 1 akun Admin bawaan dan 100 stok tiket:
- **Username**: `admin`
- **Password**: `admin123`
- **Role**: `Admin`

---

## 3. Struktur Direktori & Ringkasan File

```text
tubes-alpro/
├── main.go          # Titik masuk program & pengisian data awal
├── types.go         # Konstanta dan struct (cetakan data) aplikasi
├── main-menu.go     # Menu utama dan pengarah menu sesuai peran (role)
├── auth.go          # Halaman Login dan Daftar Akun
├── pesan-tiket.go   # Alur pemesanan tiket, hitung harga, dan bukti transaksi
├── admin.go         # Fitur Admin: daftar pengguna, daftar transaksi, tambah stok
├── storage.go       # Baca & tulis data pengguna/transaksi ke file data.json
├── ui_helper.go     # Pembantu tampilan terminal (garis, header, input, format Rp)
├── data.json        # File penyimpanan data lokal (dibuat otomatis saat simpanData)
├── go.mod           # Identitas modul Go proyek ini
├── .gitignore       # Mengabaikan data.json agar tidak ikut terunggah ke Git
├── requirements.md  # Catatan spesifikasi fitur yang diinginkan
└── README.md        # Dokumentasi proyek ini
```

---

## 4. Alur Jalan Program (Dari Awal Sampai Selesai)

```text
[Mulai]
   │
   ▼
main() di main.go
   ├── Panggil buatDataAwal() -> buat stok 100 & akun admin bawaan
   └── Panggil printMenuUtama(&data) di main-menu.go
          │
          ▼
   Loop Menu Utama (terus berulang sampai pilih 0. Keluar):
     1. Tampilkan Header, PesanStatus (jika ada), Info Akun (jika login), Info Tiket
     2. Cek PenggunaAktif:
        ├── Belum login (nil)  ──▶ menuTamu()
        │                            ├── 1. Masuk         ──▶ printMenuLogin() [auth.go]
        │                            ├── 2. Daftar Akun   ──▶ printMenuDaftar() [auth.go]
        │                            ├── 3. Pesan Tiket   ──▶ printPesanTiket() [pesan-tiket.go]
        │                            └── 0. Keluar        ──▶ keluarAplikasi()
        │
        ├── Role == Admin      ──▶ menuAdmin()
        │                            ├── 1. Daftar Pengguna  ──▶ printDaftarPengguna() [admin.go]
        │                            ├── 2. Daftar Transaksi ──▶ printDaftarTransaksi() [admin.go]
        │                            ├── 3. Tambah Stok      ──▶ printTambahStok() [admin.go]
        │                            ├── 4. Logout           ──▶ PenggunaAktif = nil
        │                            └── 0. Keluar           ──▶ keluarAplikasi()
        │
        └── Role == Pengunjung ──▶ menuPengunjung()
                                     ├── 1. Pesan Tiket   ──▶ printPesanTiket() [pesan-tiket.go]
                                     ├── 2. Logout        ──▶ PenggunaAktif = nil
                                     └── 0. Keluar        ──▶ keluarAplikasi()
```

---

## 5. Penjelasan Detail Setiap File & Fungsi

### a. `main.go` — Titik Awal Program
File [main.go](file:///d:/alpro/tubes-alpro/main.go) adalah file paling pertama yang dijalankan oleh Go saat program dimulai. Isinya sangat ringkas karena seluruh logika sudah dipisah ke file lain.

- **`buatDataAwal() DataAplikasi`**
  - Membuat variabel `data` bertipe `DataAplikasi`.
  - Mengisi stok awal `data.StokTiket = 100`.
  - Memasukkan akun admin default (`admin` / `admin123` dengan `RoleAdmin`) ke daftar pengguna.
  - Mengembalikan `data` yang siap dipakai.
- **`main()`**
  - Memanggil `buatDataAwal()`, lalu mengirim alamat `&data` ke `printMenuUtama(&data)` untuk memulai tampilan aplikasi.

---

### b. `types.go` — Cetakan Data & Aturan Tetap
File [types.go](file:///d:/alpro/tubes-alpro/types.go) berisi semua konstanta dan `struct` yang menjadi "kamus data" bersama bagi seluruh file.

#### Konstanta
- **Peran Pengguna**: `RoleTamu = ""`, `RolePengunjung = "Pengunjung"`, `RoleAdmin = "Admin"`.
- **Harga Tiket**: `HargaWeekday = 20000` (Senin–Jumat) dan `HargaWeekend = 30000` (Sabtu–Minggu).

#### Struct
- **`Pengguna`**: Menyimpan data satu akun (`Username`, `Password`, `Role`).
- **`Transaksi`**: Menyimpan detail satu kali pembelian tiket (`ID`, `Username`, `Umur`, `Kategori`, `Hari`, `TipeHari`, `JumlahTiket`, `HargaSatuan`, `TotalHarga`, `Tanggal`).
- **`DataAplikasi`**: Menyimpan kondisi aplikasi yang sedang berjalan:
  - `PenggunaAktif *Pengguna` — menunjuk ke akun yang sedang login (`nil` jika belum login).
  - `StokTiket int` — sisa tiket yang tersedia saat ini.
  - `PesanStatus string` — pesan notifikasi satu kali tampil (misalnya `"Selamat anda berhasil login!"`).
  - `DaftarPengguna []Pengguna` — daftar akun yang ukurannya bertambah sesuai data.
  - `DaftarTransaksi []Transaksi` — daftar riwayat transaksi yang ukurannya bertambah sesuai data.

---

### c. `main-menu.go` — Pengatur Menu Utama
File [main-menu.go](file:///d:/alpro/tubes-alpro/main-menu.go) bertugas menampilkan halaman utama dan mengarahkan pilihan pengguna ke halaman yang tepat sesuai status login.

- **`printMenuUtama(data *DataAplikasi)`**
  - Berjalan dalam perulangan `for` tanpa henti hingga pengguna memilih keluar (`return`).
  - Setiap putaran: menampilkan header, menampilkan `PesanStatus` lewat `printFlashMessage(data)`, menampilkan info akun bila `PenggunaAktif != nil`, dan selalu menampilkan info stok & harga tiket (`printTicketInfo`).
  - Memilih handler menu berdasarkan siapa yang sedang memakai aplikasi: `menuTamu` (belum login), `menuAdmin` (`RoleAdmin`), atau `menuPengunjung` (`RolePengunjung`).
- **`cetakInfoAkun(akun *Pengguna)`**
  - Menampilkan `Username` dan `Role` pengguna yang sedang login.
- **`menuTamu(data *DataAplikasi) bool`**
  - Menampilkan opsi `1. Masuk`, `2. Daftar Akun`, `3. Pesan Tiket`, `0. Keluar`. Mengembalikan `false` jika pengguna memilih keluar.
- **`menuPengunjung(data *DataAplikasi) bool`**
  - Menampilkan opsi `1. Pesan Tiket`, `2. Logout`, `0. Keluar`. Saat Logout, `data.PenggunaAktif` di-reset menjadi `nil`.
- **`menuAdmin(data *DataAplikasi) bool`**
  - Menampilkan opsi `1. Daftar Pengguna`, `2. Daftar Transaksi`, `3. Tambah Stok Tiket`, `4. Logout`, `0. Keluar`.
- **`keluarAplikasi() bool`**
  - Mencetak pesan penutup dan mengembalikan `false` untuk menghentikan loop di `printMenuUtama`.

---

### d. `auth.go` — Masuk (Login) & Daftar Akun
File [auth.go](file:///d:/alpro/tubes-alpro/auth.go) menangani proses masuk (autentikasi) dan pendaftaran akun baru.

- **`printMenuLogin(data *DataAplikasi)`**
  - Menampilkan header `Login` dengan petunjuk ketik `0` pada username untuk kembali ke menu utama.
  - Memvalidasi bahwa `username` dan `password` tidak kosong.
  - Mencocokkan `username` dengan setiap elemen di `data.DaftarPengguna`:
    - Jika username cocok dan password benar: `data.PenggunaAktif` diarahkan ke akun tersebut (`&data.DaftarPengguna[i]`), `PesanStatus` diisi `"Selamat anda berhasil login!"`, lalu kembali ke menu utama.
    - Jika username cocok tetapi password salah: `PesanStatus` diisi `"Password yang anda masukkan salah"`.
    - Jika sampai akhir daftar username tidak ditemukan: `PesanStatus` diisi `"Akun tidak ditemukan, pastikan username atau password yang anda masukkan benar."`.
- **`printMenuDaftar(data *DataAplikasi)`**
  - Menampilkan header `Daftar Akun` dengan opsi ketik `0` untuk batal.
  - Memastikan `username` dan `password` terisi.
  - Menambahkan akun baru dengan `Role: RolePengunjung` ke `data.DaftarPengguna`.
  - Memanggil `simpanData(data)` untuk menyimpan ke `data.json`. Jika penyimpanan gagal, akun yang baru ditambahkan dibatalkan (*rollback*) agar data tetap konsisten.
  - Jika berhasil, mengisi `PesanStatus` `"Akun anda telah terdaftar, sekarang anda bisa login"` dan kembali.

---

### e. `pesan-tiket.go` — Pemesanan Tiket & Bukti Transaksi
File [pesan-tiket.go](file:///d:/alpro/tubes-alpro/pesan-tiket.go) menangani seluruh proses pembelian tiket oleh pengguna.

- **`printPesanTiket(data *DataAplikasi)`**
  - Mengecek apakah pengguna sudah login (`data.PenggunaAktif == nil`). Jika belum, langsung kembali ke menu utama dengan pesan peringatan.
  - Menjalankan loop pemesanan selama stok masih ada (`StokTiket > 0`).
  - Meminta input umur (`inputUmur`), menentukan kategori (`kategoriUmur`), memilih hari (`pilihHari`), dan memasukkan jumlah tiket (`inputJumlahTiket`).
  - Menghitung `total := hargaSatuan * jumlah`, membuat data `Transaksi` lengkap dengan waktu lokal (`time.Now().Format("2006-01-02 15:04")`), menyimpannya ke `data.DaftarTransaksi`, dan mengurangi `data.StokTiket`.
  - Memanggil `simpanData(data)`. Jika gagal menulis ke file, jumlah transaksi, isi array, dan stok tiket dikembalikan ke kondisi semula (*rollback*).
  - Menampilkan struk lewat `cetakBuktiTransaksi(...)`, lalu menunggu Enter (`pauseScreen`) sebelum mengulang pemesanan berikutnya.
- **`inputUmur() (int, bool)`**
  - Membaca teks umur. Jika pengguna mengetik `selesai` (tidak peka huruf besar/kecil), mengembalikan `(0, true)` untuk berhenti dan kembali ke menu utama. Jika bukan bilangan bulat `>= 0`, meminta input ulang.
- **`kategoriUmur(umur int) string`**
  - Mengembalikan `"Anak-anak"` jika `umur <= 17`, dan `"Dewasa"` jika `18` ke atas.
- **`pilihHari() (string, string, int)`**
  - Menampilkan daftar hari `1` (Senin) sampai `7` (Minggu), membaca angka pilihan, dan mengambil detail hari serta harganya via `getDayNameAndPrice`.
- **`inputJumlahTiket(stokTersedia int) int`**
  - Memvalidasi jumlah tiket harus bilangan bulat `>= 1` dan tidak melebihi `stokTersedia`.
- **`cetakBuktiTransaksi(...)`**
  - Mencetak kotak struk berisi nomor transaksi, nama pembeli, kategori umur, hari kunjungan, harga satuan, jumlah tiket, total bayar, dan sisa stok tiket.

---

### f. `admin.go` — Halaman Khusus Admin, Pencarian & Pengurutan
File [admin.go](file:///d:/alpro/tubes-alpro/admin.go) berisi seluruh fitur manajemen untuk Admin, termasuk implementasi algoritma **Insertion Sort** dan **Binary Search**.

#### 1. Manajemen Daftar Pengguna
- **`printDaftarPengguna(data *DataAplikasi)`**
  - Saat dibuka, langsung mengurutkan pengguna **A–Z** (`urutkanPengguna(data, true)`) sebagai tampilan default.
  - Menyediakan menu:
    1. `Cari Pengguna`: membaca awalan username (`kataCari`, diubah ke huruf kecil), memanggil `cariRentangPengguna`, dan menampilkan hasil yang cocok di tabel.
    2. `Urutkan dari A-Z`: memanggil `urutkanPengguna(data, true)` dan mereset filter pencarian.
    3. `Urutkan dari Z-A`: memanggil `urutkanPengguna(data, false)` dan mereset filter pencarian.
    0. `Kembali`.
- **`cetakTabelPengguna(data *DataAplikasi)` & `cetakTabelPenggunaDariDaftar(daftar []Pengguna)`**
  - Mencetak tabel berbingkai rapi (`No`, `Username`, `Role`) baik dari array utama maupun dari slice hasil pencarian.
- **`urutkanPengguna(data *DataAplikasi, menaik bool)`**
  - Mengurutkan `data.DaftarPengguna` menggunakan **Insertion Sort** berdasarkan `Username` (case-insensitive / mengabaikan huruf besar-kecil).
  - Parameter `menaik = true` mengurutkan A–Z, sedangkan `false` mengurutkan Z–A.
  - **Detail penting**: Sebelum menggeser isi array, fungsi menyimpan salinan `PenggunaAktif`. Setelah pengurutan selesai, fungsi mencari ulang posisi baru `PenggunaAktif` di dalam array sehingga pointer akun Admin yang sedang login tidak salah menunjuk ke pengguna lain akibat pergeseran posisi array.
- **`cariRentangPengguna(data *DataAplikasi, username string, menaik bool) (int, int)`**
  - Mencari semua pengguna yang `Username`-nya **diawali** oleh kata kunci (`strings.HasPrefix`) menggunakan **Binary Search** pada array yang sudah terurut.
  - Ketika satu kecocokan ditemukan di indeks `tengah`, fungsi melebarkan batas ke kiri (`awal`) dan ke kanan (`akhir`) untuk mengambil seluruh pengguna dengan awalan yang sama, lalu mengembalikan rentang `[awal, akhir)` (atau `-1, -1` jika tidak ada).

#### 2. Manajemen Daftar Transaksi
- **`printDaftarTransaksi(data *DataAplikasi)`**
  - Saat dibuka, langsung mengurutkan transaksi dari **terbaru ke terlama** (`urutkanTransaksiTanggal(data, true)`).
  - Menyediakan menu:
    1. `Cari Pembeli`: memindai `data.DaftarTransaksi` dan mengumpulkan transaksi yang `Username`-nya diawali kata kunci (`strings.HasPrefix`).
    2. `Urutkan dari transaksi terbaru -> terlama` (`urutkanTransaksiTanggal(data, true)`).
    3. `Urutkan dari transaksi terlama -> terbaru` (`urutkanTransaksiTanggal(data, false)`).
    4. `Urutkan dari total terbesar -> terkecil` (`urutkanTransaksiTotal(data, true)`).
    5. `Urutkan dari total terkecil -> terbesar` (`urutkanTransaksiTotal(data, false)`).
    0. `Kembali`.
- **`cetakTabelTransaksi(data *DataAplikasi)` & `cetakTabelTransaksiDariDaftar(daftar []Transaksi)`**
  - Mencetak tabel riwayat transaksi berisi kolom `No`, `Pembeli`, `Kategori`, `Hari`, `Jml`, `Total`, dan `Tanggal`.
- **`urutkanTransaksiTanggal(data *DataAplikasi, terbaruDulu bool)`**
  - Mengurutkan `data.DaftarTransaksi` menggunakan **Insertion Sort** berdasarkan string `Tanggal` (format `"YYYY-MM-DD HH:MM"` dapat langsung dibandingkan secara leksikografis/alfabetis).
- **`urutkanTransaksiTotal(data *DataAplikasi, terbesarDulu bool)`**
  - Mengurutkan `data.DaftarTransaksi` menggunakan **Insertion Sort** berdasarkan nilai `TotalHarga`.

#### 3. Manajemen Stok Tiket
- **`printTambahStok(data *DataAplikasi)`**
  - Menampilkan stok saat ini, membaca jumlah tambahan (`>= 0`, ketik `0` untuk kembali), menambahkan ke `data.StokTiket`, dan mengisi `PesanStatus` dengan ringkasan stok baru.

---

### g. `storage.go` — Penyimpanan Data ke File JSON
File [storage.go](file:///d:/alpro/tubes-alpro/storage.go) menangani pembacaan dan penulisan data secara lokal ke file `data.json` tanpa database.

- **Konstanta & Struct Internal**:
  - `fileDataAplikasi = "data.json"` — nama file penyimpanan.
  - `dataPersisten` — struct perantara untuk format JSON yang memiliki field `daftar_pengguna` dan `daftar_transaksi`.
- **`simpanData(data *DataAplikasi) error`**
  - Mengubah daftar pengguna dan transaksi menjadi format JSON rapi (`json.MarshalIndent`), lalu menyimpannya ke `data.json` dengan izin akses `0600`.
  - Fungsi ini dipanggil setiap kali ada pengguna baru mendaftar (`auth.go`) atau transaksi baru terjadi (`pesan-tiket.go`).
- **`muatData(data *DataAplikasi) error`**
  - Membaca `data.json` (jika file belum ada, fungsi mengembalikan `nil` agar aplikasi tetap berjalan normal), lalu memuat daftar pengguna dan transaksi tanpa batas jumlah yang ditentukan aplikasi.
  - *Catatan implementasi saat ini*: Fungsi `muatData` sudah disiapkan di `storage.go`, namun di [main.go](file:///d:/alpro/tubes-alpro/main.go) belum dipanggil di awal program. Selain itu, `StokTiket` disimpan di memori selama program berjalan (belum ikut disimpan di dalam `dataPersisten`).

---

### h. `ui_helper.go` — Alat Bantu Tampilan Terminal & Input
File [ui_helper.go](file:///d:/alpro/tubes-alpro/ui_helper.go) berisi fungsi-fungsi kecil yang dipakai ulang oleh hampir semua file untuk menjaga tampilan terminal konsisten (lebar `lebarUI = 70` karakter) dan mencegah error saat membaca input keyboard.

- **Tampilan Layar**:
  - `clearScreen()` — membersihkan terminal dengan kode ANSI `\033[H\033[2J`.
  - `printDivider()` — mencetak garis tipis `---` sepanjang 70 karakter.
  - `printDoubleDivider()` — mencetak garis ganda `===` sepanjang 70 karakter.
  - `printHeader(judul, subjudul string)` — membersihkan layar lalu mencetak judul (huruf kapital) dan subjudul di antara garis ganda.
  - `printFlashMessage(data *DataAplikasi)` — mencetak `[INFO] ...` jika `PesanStatus` tidak kosong, lalu langsung mengosongkannya agar tidak muncul dua kali.
  - `printTicketInfo(stok int)` — mencetak blok informasi stok tiket, harga weekday, harga weekend, serta harga hari ini secara otomatis.
- **Pembaca Input (`pembacaInput = bufio.NewReader(os.Stdin)`)**:
  - `readInput(label string) string` — menampilkan label, membaca 1 baris penuh sampai tombol Enter ditekan, lalu membuang spasi berlebih di awal/akhir.
  - `readInt(label string) (int, bool)` — memanggil `readInput` lalu mengonversi teks menjadi angka `int`. Mengembalikan `(angka, true)` jika valid, atau `(0, false)` jika bukan angka.
  - `pauseScreen()` — menahan layar dengan teks `"Tekan [Enter] untuk melanjutkan..."` sebelum berpindah tampilan.
- **Format Angka & Waktu**:
  - `formatRupiah(nominal int) string` & `formatThousands(n int) string` — mengubah angka seperti `20000` menjadi `"Rp 20.000"` dengan pemisah titik setiap 3 digit.
  - `getTodayInfo() (string, int)` — membaca hari saat ini dari jam sistem (`time.Now().Weekday()`), mengembalikan nama hari berbahasa Indonesia dan tarifnya (`HargaWeekday` atau `HargaWeekend`).
  - `getDayNameAndPrice(pilihan int) (string, string, int, bool)` — menerjemahkan pilihan angka `1`–`7` menjadi `(namaHari, tipeHari, harga, valid)`.

---

### i. File Pendukung Lainnya
- **[go.mod](file:///d:/alpro/tubes-alpro/go.mod)**: Mendefinisikan nama modul `tubes-alpro` dan versi Go (`1.27.1`).
- **[data.json](file:///d:/alpro/tubes-alpro/data.json)**: File JSON lokal tempat menyimpan data pengguna (`daftar_pengguna`) dan riwayat transaksi (`daftar_transaksi`).
- **[.gitignore](file:///d:/alpro/tubes-alpro/.gitignore)**: Berisi `data.json` agar data lokal pengguna tidak ikut masuk ke riwayat commit Git.
- **[requirements.md](file:///d:/alpro/tubes-alpro/requirements.md)**: Dokumen kebutuhan awal yang menjadi acuan alur menu dan fitur aplikasi.
