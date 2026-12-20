package main
import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// printPesanTiket menampilkan halaman pemesanan tiket berulang hingga selesai atau stok habis.
func printPesanTiket(data *DataAplikasi) {
	if data.PenggunaAktif == nil {
		data.PesanStatus = "Silakan login terlebih dahulu untuk memesan tiket."
		return
	}

	for {
		if data.JmlTransaksi >= MaksTransaksi {
			data.PesanStatus = "Riwayat transaksi sudah mencapai batas penyimpanan."
			return
		}

		// Header
		printHeader("Pesan Tiket", "Ketik 'selesai' pada input umur untuk kembali ke menu utama")
		printTicketInfo(data.StokTiket) // Tampilkan stok tiket
		printDivider()

		if data.StokTiket <= 0 {
			fmt.Println("Maaf, tiket telah habis. Tidak dapat melakukan pemesanan lagi.")
			pauseScreen()
			return
		}

		fmt.Printf("Pemesanan Tiket (Transaksi ke-%d)\n", data.JmlTransaksi+1)

		umur, batal := inputUmur()
		if batal {
			return
		}

		kategori := kategoriUmur(umur)
		hari, tipeHari, hargaSatuan := pilihHari()
		jumlah := inputJumlahTiket(data.StokTiket)

		total := hargaSatuan * jumlah

		namaPembeli := "Tamu (Belum Login)"
		if data.PenggunaAktif != nil {
			namaPembeli = data.PenggunaAktif.Username
		}

		transaksi := Transaksi{
			ID:          data.JmlTransaksi + 1,
			Username:    namaPembeli,
			Umur:        umur,
			Kategori:    kategori,
			Hari:        hari,
			TipeHari:    tipeHari,
			JumlahTiket: jumlah,
			HargaSatuan: hargaSatuan,
			TotalHarga:  total,
			Tanggal:     time.Now().Format("2006-01-02 15:04"),
		}
		indexTransaksi := data.JmlTransaksi
		data.DaftarTransaksi[indexTransaksi] = transaksi
		data.JmlTransaksi++
		data.StokTiket -= jumlah
		if err := simpanData(data); err != nil {
			data.JmlTransaksi--
			data.DaftarTransaksi[data.JmlTransaksi] = Transaksi{}
			data.StokTiket += jumlah
			data.PesanStatus = "Gagal menyimpan transaksi: " + err.Error()
			return
		}

		cetakBuktiTransaksi(transaksi.ID, namaPembeli, umur, kategori, hari, tipeHari, hargaSatuan, jumlah, total, data.StokTiket)
		pauseScreen()
	}
}

// Bagian input umur
func inputUmur() (int, bool) {
	for {
		input := readInput("Umur (ketik 'selesai' untuk membatalkan dan kembali ke menu utama): ")
		if strings.EqualFold(input, "selesai") {
			return 0, true
		}
		umur, err := strconv.Atoi(input)
		if err != nil || umur < 0 {
			fmt.Println("Masukkan umur berupa bilangan bulat >= 0.")
			continue
		}

		return umur, false // return false supaya program tidak me-return true yg dimana true = membatalkan program
	}
}

// Tentukan kategori anak-anak / dewasa (0-17 Anak-anak, 18+ Dewasa)
func kategoriUmur(umur int) string {
	if umur <= 17 {
		return "Anak-anak"
	}
	return "Dewasa"
}

// Menu untuk pilih hari
func pilihHari() (string, string, int) {
	fmt.Println("\nPilih Hari Kunjungan:")
	fmt.Println("  1. Senin")
	fmt.Println("  2. Selasa")
	fmt.Println("  3. Rabu")
	fmt.Println("  4. Kamis")
	fmt.Println("  5. Jumat")
	fmt.Println("  6. Sabtu")
	fmt.Println("  7. Minggu")

	for {
		// Pilih hari
		pilihan, ok := readInt("Pilih hari (1-7): ")
		if !ok {
			fmt.Println("Masukkan angka 1 sampai 7.")
			continue
		}

		// Ambil nama hari, tipe (weekday atau weekend), harga di hari tersebut, dan pilihan harinya valid/tidak
		hari, tipeHari, harga, valid := getDayNameAndPrice(pilihan)
		if !valid {
			fmt.Println("Pilihan hari tidak valid. Pilih antara 1 sampai 7.")
			continue
		}

		return hari, tipeHari, harga
	}
}

// Jumlah tiket
func inputJumlahTiket(stokTersedia int) int {
	for {
		jumlah, ok := readInt("Jumlah tiket     : ")
		if !ok || jumlah <= 0 {
			fmt.Println("Minimal jumlah tiket adalah 1")
			continue
		}

		if jumlah > stokTersedia {
			fmt.Printf("Stok tidak mencukupi. Tiket tersedia hanya %d.\n", stokTersedia)
			continue
		}

		return jumlah
	}
}

// Tampilkan bukti transaksi
func cetakBuktiTransaksi(
	transaksiKe int,
	namaPembeli string,
	umur int,
	kategori string,
	hari string,
	tipeHari string,
	hargaSatuan int,
	jumlah int,
	total int,
	sisaTiket int,
) {
	fmt.Println()
	printDoubleDivider()
	fmt.Printf("  BUKTI TRANSAKSI KE-%d\n", transaksiKe)
	printDivider()
	fmt.Printf("  Pembeli        : %s\n", namaPembeli)
	fmt.Printf("  Tiket untuk    : %s (%d tahun)\n", kategori, umur)
	fmt.Printf("  Hari           : %s (%s)\n", hari, tipeHari)
	fmt.Printf("  Harga Satuan   : %s\n", formatRupiah(hargaSatuan))
	fmt.Printf("  Jumlah Tiket   : %d tiket\n", jumlah)
	printDivider()
	fmt.Printf("  Total          : %s\n", formatRupiah(total))
	fmt.Printf("  Sisa Tiket     : %d tiket\n", sisaTiket)
	printDoubleDivider()
}
