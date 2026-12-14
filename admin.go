package main
import "fmt"

// Menampilkan halaman Daftar Pengguna
func printDaftarPengguna(data *DataAplikasi) {
	catatanStatus := "A-Z (Default)" // TODO: untuk menyesuaikan sesuai sorting yang aktif

	for {
		// Header
		printHeader("Daftar Pengguna", "Daftar Pengguna Sistem Tiket Wisata")
		fmt.Printf("Diurutkan dari: %s\n\n", catatanStatus) // Sorting
		cetakTabelPengguna(data)

		fmt.Println("\nMenu Daftar Pengguna:")
		fmt.Println("  1. Cari Pengguna")
		fmt.Println("  2. Urutkan dari A-Z")
		fmt.Println("  3. Urutkan dari Z-A")
		fmt.Println("  0. Kembali")
		printDivider()

		pilihan := readInput("Pilih menu: ")
		switch pilihan {
			case "1":
				kataCari := readInput("Masukkan username: ")
				// TODO (Tahap Logika): Implementasi Binary Search pada array DaftarPengguna.
				catatanStatus = fmt.Sprintf("[Preview UI] Pencarian username '%s' (Binary Search akan diimplementasikan di tahap logika).", kataCari)
			case "2":
				// TODO (Tahap Logika): Implementasi Insertion Sort A-Z pada array DaftarPengguna.
				catatanStatus = "[Preview UI] Urutan diubah ke A-Z (Insertion Sort akan diimplementasikan di tahap logika)."
			case "3":
				// TODO (Tahap Logika): Implementasi Insertion Sort Z-A pada array DaftarPengguna.
				catatanStatus = "[Preview UI] Urutan diubah ke Z-A (Insertion Sort akan diimplementasikan di tahap logika)."
			case "0":
				return
			default:
				catatanStatus = "Pilihan menu tidak valid. Silakan pilih 0-3."
		}
	}
}

// Menampilkan tabel daftar pengguna
func cetakTabelPengguna(data *DataAplikasi) {

	// Table Header
	fmt.Printf("+-----+----------------------+----------------+\n")
	fmt.Printf("| %-3s | %-20s | %-14s |\n", "No", "Username", "Role")
	fmt.Printf("+-----+----------------------+----------------+\n")

	if data.JmlPengguna == 0 {
		fmt.Printf("| %-43s |\n", "Belum ada data pengguna.") // Jika belum ada pengguna yang tercatat (login)
	} else {
		for i := 0; i < data.JmlPengguna; i++ {
			akun := data.DaftarPengguna[i]
			fmt.Printf("| %-3d | %-20s | %-14s |\n", i+1, akun.Username, akun.Role)
		}
	}
	fmt.Printf("+-----+----------------------+----------------+\n")
}

// Menampilkan halaman Daftar Transaksi
func printDaftarTransaksi(data *DataAplikasi) {
	catatanStatus := "Transaksi terbaru -> terlama"

	for {
		// Header
		printHeader("Daftar Transaksi (Admin)", "Pantau, cari, dan urutkan riwayat transaksi")
		fmt.Printf("Diurutkan dari: %s\n\n", catatanStatus)
		cetakTabelTransaksi(data)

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
				kataCari := readInput("Masukkan username pembeli yang dicari: ")
				// TODO (Tahap Logika): Implementasi pencarian pembeli pada array DaftarTransaksi.
				catatanStatus = fmt.Sprintf("[Preview UI] Pencarian pembeli '%s' (tahap logika berikutnya).", kataCari)
			case "2":
				catatanStatus = "[Preview UI] Urutkan dari transaksi terbaru -> terlama"
			case "3":
				catatanStatus = "[Preview UI] Urutkan dari transaksi terlama -> terbaru"
			case "4":
				catatanStatus = "[Preview UI] Urutkan dari total terbesar -> terkecil"
			case "5":
				catatanStatus = "[Preview UI] Urutkan dari total terkecil -> terbesar"
			case "0":
				return
			default:
				catatanStatus = "Pilihan menu tidak valid. Silakan pilih 0-5."
		}
	}
}

// Menampilkan tabel daftar transaksi
func cetakTabelTransaksi(data *DataAplikasi) {
	// Table Header
	fmt.Printf("+-----+--------------+------------+--------+-----+------------+------------------+\n")
	fmt.Printf("| %-3s | %-12s | %-10s | %-6s | %-3s | %-10s | %-16s |\n",
		"No", "Pembeli", "Kategori", "Hari", "Jml", "Total", "Tanggal")
	fmt.Printf("+-----+--------------+------------+--------+-----+------------+------------------+\n")

	if data.JmlTransaksi == 0 {
		fmt.Printf("| %-77s |\n", "Belum ada data transaksi.") // Jika belum ada transaksi
	} else {
		for i := 0; i < data.JmlTransaksi; i++ {
			trx := data.DaftarTransaksi[i]
			fmt.Printf("| %-3d | %-12s | %-10s | %-6s | %-3d | %-10s | %-16s |\n",
				i+1, trx.Username, trx.Kategori, trx.Hari, trx.JumlahTiket, formatRupiah(trx.TotalHarga), trx.Tanggal)
		}
	}
	fmt.Printf("+-----+--------------+------------+--------+-----+------------+------------------+\n")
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
