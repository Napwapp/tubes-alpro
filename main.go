package main

// Preview awal, akan dihapus ketika sudah tak dibutuhkan
func buatDataAwal() DataAplikasi {
	var data DataAplikasi
	data.StokTiket = 100

	// Data dummy pengguna untuk preview tabel Daftar Pengguna.
	data.DaftarPengguna[0] = Pengguna{Username: "admin", Password: "123", Role: RoleAdmin}
	data.DaftarPengguna[1] = Pengguna{Username: "budi", Password: "123", Role: RolePengunjung}
	data.DaftarPengguna[2] = Pengguna{Username: "siti", Password: "123", Role: RolePengunjung}
	data.JmlPengguna = 3

	// Data dummy transaksi untuk preview tabel Daftar Transaksi.
	data.DaftarTransaksi[0] = Transaksi{
		ID:          1,
		Username:    "siti",
		Umur:        12,
		Kategori:    "Anak-anak",
		Hari:        "Sabtu",
		TipeHari:    "Weekend",
		JumlahTiket: 2,
		HargaSatuan: HargaWeekend,
		TotalHarga:  60000,
		Tanggal:     "2026-12-14 10:15",
	}
	data.DaftarTransaksi[1] = Transaksi{
		ID:          2,
		Username:    "budi",
		Umur:        24,
		Kategori:    "Dewasa",
		Hari:        "Senin",
		TipeHari:    "Weekday",
		JumlahTiket: 3,
		HargaSatuan: HargaWeekday,
		TotalHarga:  60000,
		Tanggal:     "2026-12-13 14:30",
	}
	data.JmlTransaksi = 2

	return data
}

func main() {
	data := buatDataAwal()
	printMenuUtama(&data)
}
