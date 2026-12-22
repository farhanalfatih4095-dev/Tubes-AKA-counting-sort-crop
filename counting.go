package main

// countingSortIterative mengurutkan bilangan bulat dengan Counting Sort.
// Offset minimum membuat algoritma tetap mendukung nilai negatif.
func countingSortIterative(data []int) []int {
	if len(data) == 0 {
		return []int{}
	}
	minV, maxV := minMax(data)
	k := maxV - minV + 1
	count := make([]int, k)
	for _, value := range data {
		count[value-minV]++
	}

	result := make([]int, 0, len(data))
	for i, frequency := range count {
		for j := 0; j < frequency; j++ {
			result = append(result, i+minV)
		}
	}
	return result
}

// ---------------------------------------------------------------------------
// Versi REKURSIF (divide and conquer)
//
// Prinsip Counting Sort sama dengan versi iteratif. Perbedaannya, setiap loop
// diganti rekursi yang MEMBELAH rentang menjadi dua bagian, bukan mengurangi
// ukuran masalah satu per satu.
//
//   - countValuesRecursive     : membagi indeks input [lo,hi) menjadi dua.
//     T(n) = 2T(n/2) + Θ(1)   => Θ(n), kedalaman ⌈log2 n⌉ + 1
//   - writeValuesRecursive     : membagi indeks array count [lo,hi) menjadi dua,
//     menulis dari kiri ke kanan sehingga urutan hasil tetap menaik.
//     W(k) = 2W(k/2) + Θ(1)   => Θ(k), kedalaman ⌈log2 k⌉ + 1
//   - appendFrequencyRecursive : membagi jumlah pengulangan menjadi dua.
//     A(f) = 2A(f/2) + Θ(1)   => Θ(f), kedalaman ⌈log2 f⌉ + 1
//
// Total waktu Θ(n + k), dengan kedalaman stack hanya O(log n + log k) sehingga
// tidak ada risiko stack membengkak seperti rekursi linear T(n) = T(n-1) + Θ(1)
// yang kedalamannya n.
// ---------------------------------------------------------------------------

func countingSortRecursive(data []int) []int {
	if len(data) == 0 {
		return []int{}
	}
	minV, maxV := minMax(data)
	count := make([]int, maxV-minV+1)
	countValuesRecursive(data, 0, len(data), minV, count)
	result := make([]int, 0, len(data))
	writeValuesRecursive(count, 0, len(count), minV, &result)
	return result
}

// countValuesRecursive menghitung frekuensi data[lo:hi] ke dalam count.
func countValuesRecursive(data []int, lo, hi, minV int, count []int) {
	if hi-lo <= 0 {
		return
	}
	if hi-lo == 1 { // kasus dasar: satu elemen
		count[data[lo]-minV]++
		return
	}
	mid := lo + (hi-lo)/2
	countValuesRecursive(data, lo, mid, minV, count)
	countValuesRecursive(data, mid, hi, minV, count)
}

// writeValuesRecursive menulis nilai untuk indeks count[lo:hi] ke result, dari kecil ke besar.
func writeValuesRecursive(count []int, lo, hi, minV int, result *[]int) {
	if hi-lo <= 0 {
		return
	}
	if hi-lo == 1 { // kasus dasar: satu indeks nilai
		appendFrequencyRecursive(lo+minV, count[lo], result)
		return
	}
	mid := lo + (hi-lo)/2
	writeValuesRecursive(count, lo, mid, minV, result)
	writeValuesRecursive(count, mid, hi, minV, result)
}

// appendFrequencyRecursive menambahkan value sebanyak times kali ke result.
func appendFrequencyRecursive(value, times int, result *[]int) {
	if times <= 0 {
		return
	}
	if times == 1 { // kasus dasar: satu kali
		*result = append(*result, value)
		return
	}
	half := times / 2
	appendFrequencyRecursive(value, half, result)
	appendFrequencyRecursive(value, times-half, result)
}

func minMax(data []int) (int, int) {
	minV, maxV := data[0], data[0]
	for _, v := range data[1:] {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	return minV, maxV
}

// maxFrequency mengembalikan frekuensi terbesar dari satu nilai pada data.
// Dipakai untuk menghitung kedalaman rekursi appendFrequencyRecursive.
func maxFrequency(data []int) int {
	if len(data) == 0 {
		return 0
	}
	minV, maxV := minMax(data)
	count := make([]int, maxV-minV+1)
	best := 0
	for _, v := range data {
		count[v-minV]++
		if count[v-minV] > best {
			best = count[v-minV]
		}
	}
	return best
}

// ceilLog2 mengembalikan e terkecil sehingga 2^e >= x (untuk x >= 1).
func ceilLog2(x int) int {
	e := 0
	for p := 1; p < x; p <<= 1 {
		e++
	}
	return e
}

// recursionDepth memberi batas atas kedalaman pemanggilan rekursif (jumlah frame):
//   - tahap hitung : ⌈log2 n⌉ + 1
//   - tahap tulis  : ⌈log2 k⌉ + 1 (writeValuesRecursive) ditambah
//     ⌈log2 f⌉ + 1 (appendFrequencyRecursive di dalamnya), f = frekuensi terbesar
func recursionDepth(n, k, maxFreq int) int {
	countDepth := ceilLog2(n) + 1
	writeDepth := ceilLog2(k) + 1 + ceilLog2(maxFreq) + 1
	return maxInt(countDepth, writeDepth)
}

func isSorted(a []int) bool {
	for i := 1; i < len(a); i++ {
		if a[i] < a[i-1] {
			return false
		}
	}
	return true
}
