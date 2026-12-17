package main

import "fmt"

func main() {
	var i int
	var g1, g2, g3, g4 string
	var berhasil bool

	berhasil = true
	for i = 1; i <= 5; i++ {
		fmt.Printf("Percobaan %d: ", i)
		fmt.Scan(&g1, &g2, &g3, &g4)
		if g1 != "merah" || g2 != "kuning" || g3 != "hijau" || g4 != "ungu" {
			berhasil = false
		}
	}
	fmt.Println("BERHASIL:", berhasil)
}