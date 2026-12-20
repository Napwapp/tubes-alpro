package main

const (
	RoleTamu       = ""
	RolePengunjung = "Pengunjung"
	RoleAdmin      = "Admin"

	HargaWeekday = 20000 // Harga tiket di hari Senin - Jumat
	HargaWeekend = 30000 // Harga tiket di hari Sabtu - Minggu
)

type Pengguna struct {
	Username string
	Password string
	Role     string
}

type Transaksi struct {
	ID          int
	Username    string
	Umur        int
	Kategori    string
	Hari        string
	TipeHari    string
	JumlahTiket int
	HargaSatuan int
	TotalHarga  int
	Tanggal     string
}

type DataAplikasi struct {
	PenggunaAktif *Pengguna
	StokTiket     int
	PesanStatus   string

	DaftarPengguna  []Pengguna
	DaftarTransaksi []Transaksi
}
