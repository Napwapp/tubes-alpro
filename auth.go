package main

// Menu halaman login
func printMenuLogin(data *DataAplikasi) {
	for {
		// Header
		printHeader("Login", "Ketik 0 pada username untuk kembali ke menu utama")
		printFlashMessage(data)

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

		akunDitemukan := false
		for i := 0; i < data.JmlPengguna; i++ {
			akun := &data.DaftarPengguna[i]
			if akun.Username == username {
				akunDitemukan = true
				if akun.Password != password {
					data.PesanStatus = "Password yang anda masukkan salah"
				} else {
					data.PenggunaAktif = akun
					data.PesanStatus = "Selamat anda berhasil login!"
					return
				}
				break
			}
		}
		if !akunDitemukan {
			data.PesanStatus = "Akun tidak ditemukan, pastikan username atau password yang anda masukkan benar."
		}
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
		if err := simpanData(data); err != nil {
			data.JmlPengguna--
			data.DaftarPengguna[data.JmlPengguna] = Pengguna{}
			data.PesanStatus = "Gagal menyimpan akun: " + err.Error()
			continue
		}
		data.PesanStatus = "Akun anda telah terdaftar, sekarang anda bisa login"
		return
	}
}
