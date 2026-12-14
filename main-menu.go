package main

import "fmt"

// Menu utama
func printMenuUtama(data *DataAplikasi) {
	for {
		// Header
		printHeader("Sistem Penjualan Tiket Wisata", "Aplikasi Pemesanan Tiket Berbasis Terminal")
		printFlashMessage(data)

		// Menampilkan informasi akun jika sudah login
		if data.PenggunaAktif != nil {
			cetakInfoAkun(data.PenggunaAktif)
			printDivider()
		}

		// Menampilkan informasi tiket
		printTicketInfo(data.StokTiket)
		printDivider()

		if data.PenggunaAktif == nil {
			if !menuTamu(data) {
				return // Tampilkan menu untuk user yg belum login
			}
		} else if data.PenggunaAktif.Role == RoleAdmin {
			if !menuAdmin(data) {
				return // Tampilkan menu admin
			}
		} else {
			if !menuPengunjung(data) {
				return // Tampilkan menu untuk user yg telah login
			}
		}
	}
}

// Informasi akun
func cetakInfoAkun(akun *Pengguna) {
	fmt.Println("Informasi Akun:")
	fmt.Printf("  - Username : %s\n", akun.Username)
	fmt.Printf("  - Role     : %s\n", akun.Role)
}

// Menu pengunjung yang belum login
func menuTamu(data *DataAplikasi) bool {
	fmt.Println("Menu Utama:")
	fmt.Println("  1. Masuk")
	fmt.Println("  2. Daftar Akun")
	fmt.Println("  3. Pesan Tiket")
	fmt.Println("  0. Keluar")
	printDivider()

	pilihan := readInput("Pilih menu: ")
	switch pilihan {
	case "1":
		printMenuLogin(data) // Masuk ke menu login
	case "2":
		printMenuDaftar(data) // Menu daftar akun
	case "3":
		printPesanTiket(data) // Menu pesan tiket
	case "0":
		return keluarAplikasi()
	default:
		data.PesanStatus = "Pilihan menu tidak valid. Silakan pilih 0-3."
	}
	return true
}

// Menu pengunjung yang sudah login
func menuPengunjung(data *DataAplikasi) bool {
	fmt.Println("Menu Utama:")
	fmt.Println("  1. Pesan Tiket")
	fmt.Println("  2. Logout")
	fmt.Println("  0. Keluar")
	printDivider()

	pilihan := readInput("Pilih menu: ")
	switch pilihan {
	case "1":
		printPesanTiket(data)
	case "2":
		data.PenggunaAktif = nil
		data.PesanStatus = "Anda berhasil logout."
	case "0":
		return keluarAplikasi()
	default:
		data.PesanStatus = "Pilihan menu tidak valid. Silakan pilih 0-2."
	}
	return true
}

// Menu admin
func menuAdmin(data *DataAplikasi) bool {
	fmt.Println("Menu Khusus Admin:")
	fmt.Println("  1. Daftar Pengguna")
	fmt.Println("  2. Daftar Transaksi")
	fmt.Println("  3. Tambah Stok Tiket")
	fmt.Println("  4. Logout")
	fmt.Println("  0. Keluar")
	printDivider()

	pilihan := readInput("Pilih menu: ")
	switch pilihan {
	case "1":
		printDaftarPengguna(data) // Masuk ke menmu daftar pengguna
	case "2":
		printDaftarTransaksi(data) // Masuk ke menu daftar transaksi
	case "3":
		printTambahStok(data) // Tambah tiket
	case "4":
		data.PenggunaAktif = nil
		data.PesanStatus = "Anda berhasil logout."
	case "0":
		return keluarAplikasi()
	default:
		data.PesanStatus = "Pilihan menu tidak valid. Silakan pilih 0-4."
	}
	return true
}

// untuk keluar program
func keluarAplikasi() bool {
	fmt.Println("\nTerima kasih telah menggunakan Sistem Penjualan Tiket Wisata.")
	return false
}
