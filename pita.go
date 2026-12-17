package main

import "fmt"

func main() {
	var n, i int
	var bunga, pita string

	fmt.Print("N: ")
	fmt.Scan(&n)

	pita = ""
	for i = 1; i <= n; i++ {
		fmt.Printf("Bunga %d: ", i)
		fmt.Scan(&bunga)
		pita = pita + bunga + " - "
	}
	fmt.Println("Pita:", pita)
}