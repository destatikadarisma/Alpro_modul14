package main
import "fmt"
func main() {
	var K, i int
	var k, akar2, suku float64

	fmt.Print("Nilai K = ")
	fmt.Scan(&K)

	akar2 = 1.0
	for i = 0; i <= K; i++ {
		k = float64(i)
		suku = ((4*k + 2) * (4*k + 2)) / ((4*k + 1) * (4*k + 3))
		akar2 = akar2 * suku
	}

	fmt.Printf("Nilai akar 2 = %.10f\n", akar2)
}