package main

import "fmt"

func main() {
	var namaProduk string = "kopi susu"

	var hargaProduk int = 10000
	var jumlahBeli int = 2

	var ratingProduk float64 = 4.8

	var apakahStokTersedia bool = true

	var totalHarga int = hargaProduk * jumlahBeli

	fmt.Println("--- NOTA PEMBELIAN ---")
	fmt.Printf("Nama Produk  : %s\n", namaProduk)
	fmt.Printf("Harga Satuan : Rp %d\n", hargaProduk)
	fmt.Printf("Jumlah Beli  : %d pcs\n", jumlahBeli)
	fmt.Printf("Total Bayar  : Rp %d\n", totalHarga)
	fmt.Printf("Rating Toko  : %.1f / 5.0\n", ratingProduk)
	fmt.Printf("Stok Aman?: %t\n", apakahStokTersedia)
}