package main

import "fmt"

func hitungTotal(harga int, jumlah int) int {
	hasilPerkalian := harga * jumlah

	return hasilPerkalian
}

func main() {
	totalPertama := hitungTotal(10000, 3)
	fmt.Printf("Total Pembelian Pertama: Rp %d\n", totalPertama)

	totalKedua := hitungTotal(15000, 2)
	fmt.Printf("Total Pembelian Kedua: Rp %d\n", totalKedua)
}