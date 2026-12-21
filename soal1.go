package main

import "fmt"

func cetakHalo(n int) {
    // Base case
    if n == 0 {
        return
    }

    fmt.Println("Halo")

    // Recursive call
    cetakHalo(n - 1)
}

func main() {
    cetakHalo(5)
}