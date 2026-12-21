package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const lebarUI = 70

var pembacaInput = bufio.NewReader(os.Stdin)

// clearScreen membersihkan layar terminal menggunakan ANSI escape sequence.
func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

// printDivider mencetak garis pemisah horizontal fixed-width.
func printDivider() {
	fmt.Println(strings.Repeat("-", lebarUI))
}

// printDoubleDivider mencetak garis pemisah ganda untuk header utama.
func printDoubleDivider() {
	fmt.Println(strings.Repeat("=", lebarUI))
}

// printHeader mencetak header halaman yang rapi dengan judul dan subjudul opsional.
func printHeader(judul, subjudul string) {
	clearScreen()
	printDoubleDivider()
	fmt.Printf("  %s\n", strings.ToUpper(judul))
	if subjudul != "" {
		fmt.Printf("  %s\n", subjudul)
	}
	printDoubleDivider()
}

// printFlashMessage menampilkan pesan notifikasi sementara jika tersedia, lalu mengosongkannya.
func printFlashMessage(data *DataAplikasi) {
	if data.PesanStatus == "" {
		return
	}
	fmt.Printf("\n[INFO] %s\n", data.PesanStatus)
	printDivider()
	data.PesanStatus = ""
}

// printTicketInfo menampilkan blok Informasi Tiket sesuai requirements.
func printTicketInfo(stok int) {
	hariIni, hargaHariIni := getTodayInfo()
	fmt.Println("Informasi Tiket:")
	fmt.Printf("  - Tiket tersedia : %d\n", stok)

	fmt.Println()
	fmt.Println("Harga untuk Dewasa (umur 18+): ")
	fmt.Printf("  - Weekday : %s (Senin - Jumat)\n", formatRupiah(HargaWeekday))
	fmt.Printf("  - Weekend : %s (Sabtu, Minggu)\n", formatRupiah(HargaWeekend))
	
	fmt.Println()
	fmt.Println("Harga untuk Anak-anak (umur 17 atau ke bawah): ")
	fmt.Printf("  - Weekday	: %s (Senin - Jumat)\n", formatRupiah(HargaWeekday/2))
	fmt.Printf("  - Weekend	: %s (Sabtu, Minggu)\n", formatRupiah(HargaWeekend/2))

	fmt.Println()
	fmt.Println("Harga Hari ini: ")
	fmt.Printf("  - Untuk Dewasa (%-6s): %s\n", hariIni, formatRupiah(hargaHariIni))
	fmt.Printf("  - Untuk Anak-anak (%-6s): %s\n", hariIni, formatRupiah(hargaHariIni))
}

// readInput membaca satu baris input dari pengguna dan menghapus spasi di awal/akhir.
func readInput(label string) string {
	fmt.Print(label)

	// Input menggunakan input bufio
	teks, err := pembacaInput.ReadString('\n')
	if err != nil {
		return strings.TrimSpace(teks)
	}
	return strings.TrimSpace(teks)
}

// readInt membaca input dari fungsi readInput dan di konversi ke integer
func readInt(label string) (int, bool) {
	input := readInput(label)
	angka, err := strconv.Atoi(input)

	if err != nil {
		return 0, false
	}

	return angka, true
}

// pauseScreen menahan layar hingga pengguna menekan Enter.
func pauseScreen() {
	fmt.Print("\nTekan [Enter] untuk melanjutkan...")
	_, _ = pembacaInput.ReadString('\n')
}

// formatRupiah memformat angka integer menjadi format mata uang Rupiah (contoh: Rp 20.000).
func formatRupiah(nominal int) string {
	if nominal < 0 {
		return "-Rp " + formatThousands(-nominal)
	}
	return "Rp " + formatThousands(nominal)
}

func formatThousands(n int) string {
	var bagian []string
	teks := strconv.Itoa(n)

	if len(teks) <= 3 {
		return teks
	}

	for len(teks) > 3 {
		bagian = append([]string{teks[len(teks)-3:]}, bagian...)
		teks = teks[:len(teks)-3]
	}

	bagian = append([]string{teks}, bagian...)
	return strings.Join(bagian, ".")
}

// getTodayInfo mengembalikan nama hari lokal (Indonesia) dan harga tiket hari ini.
func getTodayInfo() (string, int) {
	switch time.Now().Weekday() {
	case time.Monday:
		return "Senin", HargaWeekday
	case time.Tuesday:
		return "Selasa", HargaWeekday
	case time.Wednesday:
		return "Rabu", HargaWeekday
	case time.Thursday:
		return "Kamis", HargaWeekday
	case time.Friday:
		return "Jumat", HargaWeekday
	case time.Saturday:
		return "Sabtu", HargaWeekend
	case time.Sunday:
		return "Minggu", HargaWeekend
	default:
		return "Senin", HargaWeekday
	}
}

// getDayNameAndPrice mengembalikan nama hari dan harga berdasarkan pilihan menu 1-7.
func getDayNameAndPrice(pilihan int) (string, string, int, bool) {
	switch pilihan {
	case 1:
		return "Senin", "Weekday", HargaWeekday, true
	case 2:
		return "Selasa", "Weekday", HargaWeekday, true
	case 3:
		return "Rabu", "Weekday", HargaWeekday, true
	case 4:
		return "Kamis", "Weekday", HargaWeekday, true
	case 5:
		return "Jumat", "Weekday", HargaWeekday, true
	case 6:
		return "Sabtu", "Weekend", HargaWeekend, true
	case 7:
		return "Minggu", "Weekend", HargaWeekend, true
	default:
		return "", "", 0, false // jika tidak memilih antara 1-7
	}
}

func hitungTotalPendapatan(daftarTransaksi []Transaksi) int {
	var totalPendapatan int
	for _, transaksi := range daftarTransaksi {
		total := transaksi.TotalHarga
		totalPendapatan += total
	}
	return totalPendapatan
}
