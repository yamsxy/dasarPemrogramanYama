package main

import "fmt"

func hitungDigit(n int) int {
	// Base case
	if n < 10 {
		return 1
	}

	// Recursive case
	return 1 + hitungDigit(n/10)
}

func main() {
	hasil := hitungDigit(1234)

	fmt.Println("Jumlah digit:", hasil)
}
