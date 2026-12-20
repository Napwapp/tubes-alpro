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
	data.DaftarPengguna = append([]Pengguna{}, tersimpan.DaftarPengguna...)
	data.DaftarTransaksi = append([]Transaksi{}, tersimpan.DaftarTransaksi...)
	return nil
}

func simpanData(data *DataAplikasi) error {
	tersimpan := dataPersisten{
		DaftarPengguna:  append([]Pengguna{}, data.DaftarPengguna...),
		DaftarTransaksi: append([]Transaksi{}, data.DaftarTransaksi...),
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
