package main

func buatDataAwal() DataAplikasi {
	var data DataAplikasi
	data.StokTiket = 100

	// Data dummy pengguna untuk preview tabel Daftar Pengguna.
	data.DaftarPengguna = []Pengguna{
		{Username: "admin", Password: "admin123", Role: RoleAdmin},
	}

	return data
}

func main() {
	data := buatDataAwal()
	printMenuUtama(&data)
}