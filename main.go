package main

import (
	"bufio"
	"fmt"
	"os"
)

const datasetPath = "dataset/Crop_recommendation.csv"

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("====================================================")
	fmt.Println("  ANALISIS COUNTING SORT - CROP RECOMMENDATION")
	fmt.Println("  Atribut: Nitrogen (N)")
	fmt.Println("====================================================")

	values, err := loadIntegerColumn(datasetPath, "N")
	if err != nil {
		fmt.Printf("Gagal membaca dataset: %v\n", err)
		fmt.Println("Pastikan file dataset/Crop_recommendation.csv tersedia.")
		return
	}
	fmt.Printf("Dataset berhasil dimuat: %d baris data.\n", len(values))

	for {
		fmt.Println("\nMENU UTAMA")
		fmt.Println("1. Jalankan Counting Sort Iteratif")
		fmt.Println("2. Jalankan Counting Sort Rekursif")
		fmt.Println("3. Bandingkan Iteratif vs Rekursif (tabel + grafik)")
		fmt.Println("4. Analisis pengaruh rentang k terhadap waktu dan memori")
		fmt.Println("5. Uji skenario data (terurut, terbalik, semua sama, k sangat besar)")
		fmt.Println("0. Keluar")
		choice := readInt(reader, "Pilih menu: ")

		switch choice {
		case 1, 2:
			n := readSize(reader, len(values))
			input := append([]int(nil), values[:n]...)
			minV, maxV := minMax(input)
			var sorted []int
			var avg int64
			if choice == 1 {
				sorted = countingSortIterative(input)
				avg = averageOne(countingSortIterative, input, 100)
				fmt.Println("\nAlgoritma: Counting Sort Iteratif")
			} else {
				sorted = countingSortRecursive(input)
				avg = averageOne(countingSortRecursive, input, 100)
				fmt.Println("\nAlgoritma: Counting Sort Rekursif")
			}
			fmt.Printf("Jumlah data: %d (k aktual = %d)\n", n, maxV-minV+1)
			fmt.Printf("Running time rata-rata (100 pengulangan): %d ns\n", avg)
			fmt.Printf("Data terurut (maksimal 30 nilai pertama): %v\n", preview(sorted, 30))
			fmt.Printf("Hasil terurut benar: %t\n", isSorted(sorted) && len(sorted) == n)
		case 3:
			runBenchmark(reader, values)
		case 4:
			runRangeAnalysis(reader, values)
		case 5:
			runScenarioAnalysis(reader, values)
		case 0:
			fmt.Println("Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak tersedia.")
		}
	}
}

// readInt membaca satu bilangan bulat dari terminal (diulang sampai valid).
// Kalau input sudah habis (misalnya Ctrl+D), program berhenti dengan rapi.
func readInt(r *bufio.Reader, prompt string) int {
	for {
		fmt.Print(prompt)
		line, err := r.ReadString('\n')
		if err != nil && len(trimSpace(line)) == 0 {
			fmt.Println("\nInput berakhir, program selesai.")
			os.Exit(0)
		}
		v, ok := atoi(line)
		if ok {
			return v
		}
		fmt.Println("Masukkan bilangan bulat yang valid.")
	}
}

func readSize(r *bufio.Reader, max int) int {
	for {
		n := readInt(r, fmt.Sprintf("Masukkan input size (1-%d): ", max))
		if n >= 1 && n <= max {
			return n
		}
		fmt.Printf("Input size harus antara 1 sampai %d.\n", max)
	}
}

func preview(a []int, limit int) []int {
	if len(a) <= limit {
		return a
	}
	return a[:limit]
}
