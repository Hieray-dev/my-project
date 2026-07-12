package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Print("masukkan nama: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	fmt.Printf("Halo %s, selamat belajar Golang!\n", input)
}