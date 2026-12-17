package main
import "fmt"
func main() {
	var kiri, kanan, selisih float64
	var oleng bool

	for {
		fmt.Print("Masukan berat belanjaan di kedua kantong: ")
		fmt.Scan(&kiri, &kanan)
		if kiri+kanan > 150 || kiri < 0 || kanan < 0 {
			break
		}
		selisih = kiri - kanan
		if selisih < 0 {
			selisih = -selisih
		}
		oleng = selisih >= 9
		fmt.Println("Sepeda motor pak Andi akan oleng:", oleng)
	}
	fmt.Println("Proses selesai.")
}