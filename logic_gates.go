package main 

import "fmt"

func main() {
	var totalBelanja int = 120000

	fmt.Printf("Total Belanja: Rp %d\n", totalBelanja)

	if totalBelanja > 100000 {
		fmt.Println("Selamat! Anda mendapatkan diskon 10.000")
		totalBelanja = totalBelanja - 10000
	} else {
		
		fmt.Println("maaf, kamu belum mencapai batas minimal diskon")
	}

	fmt.Printf("Total yang harus dibayar: Rp %d\n", totalBelanja)
}