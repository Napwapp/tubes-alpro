package main

import "testing"

func TestHargaTiket(t *testing.T) {
	tests := []struct {
		name        string
		kategori    string
		hargaDewasa int
		want        int
	}{
		{name: "weekday anak-anak", kategori: "Anak-anak", hargaDewasa: HargaWeekday, want: 10000},
		{name: "weekend anak-anak", kategori: "Anak-anak", hargaDewasa: HargaWeekend, want: 15000},
		{name: "weekday dewasa", kategori: "Dewasa", hargaDewasa: HargaWeekday, want: 20000},
		{name: "weekend dewasa", kategori: "Dewasa", hargaDewasa: HargaWeekend, want: 30000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hargaTiket(tt.kategori, tt.hargaDewasa); got != tt.want {
				t.Errorf("hargaTiket(%q, %d) = %d, want %d", tt.kategori, tt.hargaDewasa, got, tt.want)
			}
		})
	}
}
