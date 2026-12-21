package main

import (
	"fmt"
	"strings"
)

// Menampilkan halaman Daftar Pengguna
func printDaftarPengguna(data *DataAplikasi) {
	urutkanPengguna(data, true)
	urutanMenaik := true
	catatanStatus := "A-Z (Default)"
	statusPencarian := ""
	var hasilPencarian []Pengguna
	filterAktif := false

	for {
		// Header
		printHeader("Daftar Pengguna", "Daftar Pengguna Sistem Tiket Wisata")
		fmt.Printf("Diurutkan dari: %s\n", catatanStatus)
		if statusPencarian != "" {
			fmt.Println(statusPencarian)
		}
		fmt.Println()
		if filterAktif {
			cetakTabelPenggunaDariDaftar(hasilPencarian)
		} else {
			cetakTabelPengguna(data)
		}

		fmt.Println("\nMenu Daftar Pengguna:")
		fmt.Println("  1. Cari Pengguna")
		fmt.Println("  2. Urutkan dari A-Z")
		fmt.Println("  3. Urutkan dari Z-A")
		fmt.Println("  0. Kembali")
		printDivider()

		pilihan := readInput("Pilih menu: ")
		switch pilihan {
		case "1":
			kataCari := strings.ToLower(readInput("Masukkan username: "))
			if kataCari == "" {
				statusPencarian = "Username yang dicari tidak boleh kosong."
				filterAktif = false
				continue
			}

			awal, akhir := cariRentangPengguna(data, kataCari, urutanMenaik)
			if awal == -1 {
				hasilPencarian = []Pengguna{}
				statusPencarian = fmt.Sprintf("Tidak ada username yang diawali '%s'.", kataCari)
			} else {
				hasilPencarian = append([]Pengguna(nil), data.DaftarPengguna[awal:akhir]...)
				statusPencarian = fmt.Sprintf("Ditemukan %d pengguna dengan username berawalan '%s'.", akhir-awal, kataCari)
			}
			filterAktif = true
		case "2":
			urutkanPengguna(data, true)
			urutanMenaik = true
			catatanStatus = "A-Z"
			statusPencarian = ""
			filterAktif = false
		case "3":
			urutkanPengguna(data, false)
			urutanMenaik = false
			catatanStatus = "Z-A"
			statusPencarian = ""
			filterAktif = false
		case "0":
			return
		default:
			statusPencarian = "Pilihan menu tidak valid. Silakan pilih 0-3."
		}
	}
}

// Menampilkan tabel daftar pengguna
func cetakTabelPengguna(data *DataAplikasi) {
	cetakTabelPenggunaDariDaftar(data.DaftarPengguna)
}

func cetakTabelPenggunaDariDaftar(daftar []Pengguna) {
	// Table Header
	fmt.Printf("+-----+----------------------+----------------+\n")
	fmt.Printf("| %-3s | %-20s | %-14s |\n", "No", "Username", "Role")
	fmt.Printf("+-----+----------------------+----------------+\n")

	if len(daftar) == 0 {
		fmt.Printf("| %-43s |\n", "Belum ada data pengguna.") // Jika belum ada pengguna yang tercatat (login)
	} else {
		for i, akun := range daftar {
			fmt.Printf("| %-3d | %-20s | %-14s |\n", i+1, akun.Username, akun.Role)
		}
	}
	fmt.Printf("+-----+----------------------+----------------+\n")
}

func urutkanPengguna(data *DataAplikasi, menaik bool) {
	var penggunaAktif *Pengguna
	if data.PenggunaAktif != nil {
		pengguna := *data.PenggunaAktif
		penggunaAktif = &pengguna
	}

	for i := 1; i < len(data.DaftarPengguna); i++ {
		pengguna := data.DaftarPengguna[i]
		username := strings.ToLower(pengguna.Username)
		j := i - 1
		for j >= 0 {
			usernameSebelumnya := strings.ToLower(data.DaftarPengguna[j].Username)
			if (menaik && usernameSebelumnya <= username) || (!menaik && usernameSebelumnya >= username) {
				break
			}
			data.DaftarPengguna[j+1] = data.DaftarPengguna[j]
			j--
		}
		data.DaftarPengguna[j+1] = pengguna
	}

	if penggunaAktif != nil {
		for i := range data.DaftarPengguna {
			if data.DaftarPengguna[i] == *penggunaAktif {
				data.PenggunaAktif = &data.DaftarPengguna[i]
				break
			}
		}
	}
}

func cariRentangPengguna(data *DataAplikasi, username string, menaik bool) (int, int) {
	kiri, kanan := 0, len(data.DaftarPengguna)
	for kiri < kanan {
		tengah := kiri + (kanan-kiri)/2
		usernameTengah := strings.ToLower(data.DaftarPengguna[tengah].Username)
		if strings.HasPrefix(usernameTengah, username) {
			awal, akhir := tengah, tengah+1
			for awal > 0 && strings.HasPrefix(strings.ToLower(data.DaftarPengguna[awal-1].Username), username) {
				awal--
			}
			for akhir < len(data.DaftarPengguna) && strings.HasPrefix(strings.ToLower(data.DaftarPengguna[akhir].Username), username) {
				akhir++
			}
			return awal, akhir
		}
		if (usernameTengah < username) == menaik {
			kiri = tengah + 1
		} else {
			kanan = tengah
		}
	}
	return -1, -1
}

// Menampilkan halaman Daftar Transaksi
func printDaftarTransaksi(data *DataAplikasi) {
	urutkanTransaksiTanggal(data, true)
	catatanStatus := "Transaksi terbaru -> terlama"
	statusPencarian := ""
	var hasilPencarian []Transaksi
	filterAktif := false

	for {
		// Header
		printHeader("Daftar Transaksi (Admin)", "Pantau, cari, dan urutkan riwayat transaksi")
		fmt.Printf("Diurutkan dari: %s\n", catatanStatus)
		if statusPencarian != "" {
			fmt.Println(statusPencarian)
		}
		fmt.Println()
		daftarTampil := data.DaftarTransaksi
		if filterAktif {
			daftarTampil = hasilPencarian
		}
		cetakTabelTransaksiDariDaftar(daftarTampil)
		fmt.Printf("Total Pendapatan: %s\n", formatRupiah(hitungTotalPendapatan(daftarTampil)))

		fmt.Println("\nMenu Daftar Transaksi:")
		fmt.Println("  1. Cari Pembeli (berdasarkan username)")
		fmt.Println("  2. Urutkan dari transaksi terbaru -> terlama")
		fmt.Println("  3. Urutkan dari transaksi terlama -> terbaru")
		fmt.Println("  4. Urutkan dari total terbesar -> terkecil")
		fmt.Println("  5. Urutkan dari total terkecil -> terbesar")
		fmt.Println("  0. Kembali")
		printDivider()

		pilihan := readInput("Pilih menu: ")
		switch pilihan {
		case "1":
			username := strings.ToLower(readInput("Masukkan username pembeli yang dicari: "))
			if username == "" {
				statusPencarian = "Username yang dicari tidak boleh kosong."
				filterAktif = false
				continue
			}

			hasilPencarian = hasilPencarian[:0]
			for i := range data.DaftarTransaksi {
				transaksi := data.DaftarTransaksi[i]
				if strings.HasPrefix(strings.ToLower(transaksi.Username), username) {
					hasilPencarian = append(hasilPencarian, transaksi)
				}
			}
			filterAktif = true
			if len(hasilPencarian) == 0 {
				statusPencarian = fmt.Sprintf("Tidak ada transaksi untuk username berawalan '%s'.", username)
			} else {
				statusPencarian = fmt.Sprintf("Ditemukan %d transaksi untuk username berawalan '%s'.", len(hasilPencarian), username)
			}
		case "2":
			urutkanTransaksiTanggal(data, true)
			catatanStatus = "Transaksi terbaru -> terlama"
			statusPencarian = ""
			filterAktif = false
		case "3":
			urutkanTransaksiTanggal(data, false)
			catatanStatus = "Transaksi terlama -> terbaru"
			statusPencarian = ""
			filterAktif = false
		case "4":
			urutkanTransaksiTotal(data, true)
			catatanStatus = "Total terbesar -> terkecil"
			statusPencarian = ""
			filterAktif = false
		case "5":
			urutkanTransaksiTotal(data, false)
			catatanStatus = "Total terkecil -> terbesar"
			statusPencarian = ""
			filterAktif = false
		case "0":
			return
		default:
			statusPencarian = "Pilihan menu tidak valid. Silakan pilih 0-5."
		}
	}
}

// Menampilkan tabel daftar transaksi
func cetakTabelTransaksi(data *DataAplikasi) {
	cetakTabelTransaksiDariDaftar(data.DaftarTransaksi)
}

func cetakTabelTransaksiDariDaftar(daftar []Transaksi) {
	// Table Header
	fmt.Printf("+-----+--------------+------------+--------+--------------+------------+------------------+\n")
	fmt.Printf("| %-3s | %-12s | %-10s | %-6s | %-12s | %-10s | %-16s |\n",
		"No", "Pembeli", "Kategori", "Hari", "Jumlah tiket", "Total", "Tanggal")
	fmt.Printf("+-----+--------------+------------+--------+--------------+------------+------------------+\n")

	if len(daftar) == 0 {
		fmt.Printf("| %-87s |\n", "Belum ada data transaksi.") // Jika belum ada transaksi
	} else {
		for i, trx := range daftar {
			fmt.Printf("| %-3d | %-12s | %-10s | %-6s | %-12d | %-10s | %-16s |\n",
				i+1, trx.Username, trx.Kategori, trx.Hari, trx.JumlahTiket, formatRupiah(trx.TotalHarga), trx.Tanggal)
		}
	}
	fmt.Printf("+-----+--------------+------------+--------+--------------+------------+------------------+\n")
}

func urutkanTransaksiTanggal(data *DataAplikasi, terbaruDulu bool) {
	for i := 1; i < len(data.DaftarTransaksi); i++ {
		transaksi := data.DaftarTransaksi[i]
		j := i - 1
		for j >= 0 {
			tanggalSebelumnya := data.DaftarTransaksi[j].Tanggal
			if (terbaruDulu && tanggalSebelumnya >= transaksi.Tanggal) ||
				(!terbaruDulu && tanggalSebelumnya <= transaksi.Tanggal) {
				break
			}
			data.DaftarTransaksi[j+1] = data.DaftarTransaksi[j]
			j--
		}
		data.DaftarTransaksi[j+1] = transaksi
	}
}

func urutkanTransaksiTotal(data *DataAplikasi, terbesarDulu bool) {
	for i := 1; i < len(data.DaftarTransaksi); i++ {
		transaksi := data.DaftarTransaksi[i]
		j := i - 1
		for j >= 0 {
			totalSebelumnya := data.DaftarTransaksi[j].TotalHarga
			if (terbesarDulu && totalSebelumnya >= transaksi.TotalHarga) ||
				(!terbesarDulu && totalSebelumnya <= transaksi.TotalHarga) {
				break
			}
			data.DaftarTransaksi[j+1] = data.DaftarTransaksi[j]
			j--
		}
		data.DaftarTransaksi[j+1] = transaksi
	}
}

// Menampilkan halaman tambah stok tiket.
func printTambahStok(data *DataAplikasi) {
	for {
		// Header
		printHeader("Tambah Stok Tiket", "Ketik 0 untuk kembali ke menu utama")
		fmt.Printf("Stok tiket saat ini : %d tiket\n", data.StokTiket)
		printDivider()

		jumlah, ok := readInt("Tambah stok tiket   : ")
		if !ok || jumlah < 0 {
			fmt.Println("Masukkan angka bilangan bulat lebih besar atau sama dengan 0.")
			pauseScreen()
			continue
		}
		if jumlah == 0 {
			return
		}

		data.StokTiket += jumlah
		data.PesanStatus = fmt.Sprintf("Berhasil menambahkan %d tiket. Total stok sekarang: %d.", jumlah, data.StokTiket)
		return
	}
}
