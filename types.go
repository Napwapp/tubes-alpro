package main
const (
	RoleTamu       = ""
	RolePengunjung = "Pengunjung"
	RoleAdmin      = "Admin"

	HargaWeekday = 20000 // Harga tiket di hari Senin - Jumat
	HargaWeekend = 30000 // Harga tiket di hari Sabtu - Minggu

	MaksPengguna  = 100
	MaksTransaksi = 1000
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

// DataAplikasi menyimpan state aplikasi sementara selama runtime untuk UI dan alur navigasi.
type DataAplikasi struct {
	PenggunaAktif *Pengguna
	StokTiket     int
	PesanStatus   string

	// Data dummy sementara untuk preview tampilan tabel & UI sebelum tahap logika data.
	DaftarPengguna  [MaksPengguna]Pengguna
	JmlPengguna     int
	DaftarTransaksi [MaksTransaksi]Transaksi
	JmlTransaksi    int
}
