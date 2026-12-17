package main
import "fmt"
func main() {
	var n, i, count int
	fmt.Scan(&n)
	count = 0
	for i = 1; i <= n; i++ {
		if i%2 != 0 {
			count++
		}
	}
	fmt.Println("terdapat", count, "bilangan ganjil")
}