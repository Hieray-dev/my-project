package main

import "fmt"

func main() {
	fmt.Println("--- MEMULAI PENGHITUNGAN MUNDUR ---")
	for i := 1; i <= 5; i++ {
		fmt.Printf("memproses data antrean ke-%d\n", i)
	}
	fmt.Println("--- PROSES SELESAI ---")
}