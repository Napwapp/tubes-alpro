package main

import "fmt"

// Menu halaman login
func printMenuLogin(data *DataAplikasi) {
	for {
		// Header
		printHeader("Login", "Ketik 0 pada username untuk kembali ke menu utama")
		printFlashMessage(data)

		// Preview sementara untuk uji navigasi UI
		fmt.Println("[Mode Preview UI] Ketik 'admin' untuk masuk sebagai Admin,")
		fmt.Println("atau username lain untuk masuk sebagai Pengunjung.")
		printDivider()

		// Input username
		username := readInput("Username : ")
		if username == "0" {
			return // Kembali ke menu utama
		}
		if username == "" {
			data.PesanStatus = "Username tidak boleh kosong."
			continue
		}

		// Input password
		password := readInput("Password : ")
		if password == "" {
			data.PesanStatus = "Password tidak boleh kosong."
			continue
		}

		// TODO (Tahap Logika): Ganti dengan pencocokan array DaftarPengguna dan pesan error sesuai requirements.
		role := RolePengunjung
		if username == "admin" {
			role = RoleAdmin
		}

		// Simpan data user yang login ke PenggunaAktif
		data.PenggunaAktif = &Pengguna{
			Username: username,
			Password: password,
			Role:     role,
		}
		data.PesanStatus = "Selamat anda berhasil login!"
		return
	}
}

// Menu halaman daftar akun
func printMenuDaftar(data *DataAplikasi) {
	for {
		// Header
		printHeader("Daftar Akun", "Ketik 0 pada username untuk kembali ke menu utama")
		printFlashMessage(data)

		// Input username
		username := readInput("Username : ")
		if username == "0" {
			return
		}
		if username == "" {
			data.PesanStatus = "Username tidak boleh kosong."
			continue
		}

		// Input password
		password := readInput("Password : ")
		if password == "" {
			data.PesanStatus = "Password tidak boleh kosong."
			continue
		}

		
		if data.JmlPengguna >= MaksPengguna {
			data.PesanStatus = "Jumlah akun sudah mencapai batas."
			continue
		}

		data.DaftarPengguna[data.JmlPengguna] = Pengguna{
			Username: username,
			Password: password,
			Role:     RolePengunjung,
		}
		data.JmlPengguna++
		data.PesanStatus = "Akun anda telah terdaftar, sekarang anda bisa login"
		return
	}
}
