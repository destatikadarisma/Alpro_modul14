package main

import "fmt"

func main() {
	var n, i, jumlahFaktor int
	fmt.Scan(&n)
	jumlahFaktor = 0
	for i = 1; i <= n; i++ {
		if n%i == 0 {
			jumlahFaktor++
		}
	}
	if jumlahFaktor == 2 {
		fmt.Println("prima")
	} else {
		fmt.Println("bukan prima")
	}
}