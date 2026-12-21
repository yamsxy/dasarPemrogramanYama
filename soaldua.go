package main

import "fmt"

func jumlah(n int) int {
	if n == 0 {
		return 0
	}

	return jumlah(n-1) + n
}

func main() {
	hasil := jumlah(5)
	fmt.Println("Hasil penjumlahan:", hasil)
}
