package main

import "log"

// Preview awal, akan dihapus ketika sudah tak dibutuhkan
func buatDataAwal() DataAplikasi {
	var data DataAplikasi
	data.StokTiket = 100

	// Data dummy pengguna untuk preview tabel Daftar Pengguna.
	data.DaftarPengguna[0] = Pengguna{Username: "admin", Password: "123", Role: RoleAdmin}
	data.JmlPengguna = 1

	
	data.JmlTransaksi = 0

	return data
}

func main() {
	data := buatDataAwal()
	if err := muatData(&data); err != nil {
		log.Fatalf("Gagal memuat data: %v", err)
	}
	printMenuUtama(&data)
}