package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const fileDataAplikasi = "data.json"

type dataPersisten struct {
	DaftarPengguna  []Pengguna  `json:"daftar_pengguna"`
	DaftarTransaksi []Transaksi `json:"daftar_transaksi"`
}

func muatData(data *DataAplikasi) error {
	byteData, err := os.ReadFile(fileDataAplikasi)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("membaca %s: %w", fileDataAplikasi, err)
	}

	var tersimpan dataPersisten
	if err := json.Unmarshal(byteData, &tersimpan); err != nil {
		return fmt.Errorf("membaca format %s: %w", fileDataAplikasi, err)
	}
	if len(tersimpan.DaftarPengguna) > MaksPengguna {
		return fmt.Errorf("jumlah pengguna di %s melebihi kapasitas %d", fileDataAplikasi, MaksPengguna)
	}
	if len(tersimpan.DaftarTransaksi) > MaksTransaksi {
		return fmt.Errorf("jumlah transaksi di %s melebihi kapasitas %d", fileDataAplikasi, MaksTransaksi)
	}

	data.DaftarPengguna = [MaksPengguna]Pengguna{}
	copy(data.DaftarPengguna[:], tersimpan.DaftarPengguna)
	data.JmlPengguna = len(tersimpan.DaftarPengguna)

	data.DaftarTransaksi = [MaksTransaksi]Transaksi{}
	copy(data.DaftarTransaksi[:], tersimpan.DaftarTransaksi)
	data.JmlTransaksi = len(tersimpan.DaftarTransaksi)
	return nil
}

func simpanData(data *DataAplikasi) error {
	if data.JmlPengguna < 0 || data.JmlPengguna > MaksPengguna {
		return fmt.Errorf("jumlah pengguna tidak valid: %d", data.JmlPengguna)
	}
	if data.JmlTransaksi < 0 || data.JmlTransaksi > MaksTransaksi {
		return fmt.Errorf("jumlah transaksi tidak valid: %d", data.JmlTransaksi)
	}

	tersimpan := dataPersisten{
		DaftarPengguna:  data.DaftarPengguna[:data.JmlPengguna],
		DaftarTransaksi: data.DaftarTransaksi[:data.JmlTransaksi],
	}
	byteData, err := json.MarshalIndent(tersimpan, "", "  ")
	if err != nil {
		return fmt.Errorf("menyiapkan data: %w", err)
	}
	if err := os.WriteFile(fileDataAplikasi, byteData, 0600); err != nil {
		return fmt.Errorf("menyimpan %s: %w", fileDataAplikasi, err)
	}
	return nil
}
