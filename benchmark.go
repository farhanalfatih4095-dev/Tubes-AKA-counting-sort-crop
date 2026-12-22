package main

import (
	"bufio"
	"fmt"
	"time"
)

// BenchmarkResult: hasil perbandingan waktu untuk satu ukuran input n (data asli).
type BenchmarkResult struct {
	N           int
	K           int
	IterativeNS int64
	RecursiveNS int64
}

// RangeResult: hasil analisis pengaruh rentang k (data sintetis) untuk satu pasangan (n, k).
type RangeResult struct {
	N           int
	K           int
	CountBytes  int64 // array frekuensi: k x 8 byte
	ResultBytes int64 // array hasil: n x 8 byte
	TotalBytes  int64 // count + hasil
	RecDepth    int   // batas atas kedalaman rekursi (jumlah frame)
	IterativeNS int64
	RecursiveNS int64
}

// ScenarioResult: hasil untuk satu skenario data pada n tetap.
type ScenarioResult struct {
	Name        string
	N           int
	K           int
	IterativeNS int64
	RecursiveNS int64
}

type sortFunc func([]int) []int

// sink mencegah compiler membuang pemanggilan sort yang hasilnya tidak dipakai.
var sink []int

// chooseInner menentukan berapa kali sort dijalankan dalam SATU pengukuran.
// Untuk input kecil, satu kali sort hanya puluhan nanodetik, lebih kecil dari
// resolusi timer. Dengan menjalankan banyak kali lalu membagi, hasilnya akurat.
func chooseInner(n, k int) int {
	work := n + k
	if work < 1 {
		work = 1
	}
	inner := 200000 / work
	if inner < 1 {
		inner = 1
	}
	if inner > 5000 {
		inner = 5000
	}
	return inner
}

// runBatch menjalankan f sebanyak inner kali dan mengembalikan TOTAL waktunya (ns).
func runBatch(f sortFunc, input []int, inner int) int64 {
	start := time.Now()
	for i := 0; i < inner; i++ {
		sink = f(input)
	}
	return time.Since(start).Nanoseconds()
}

// averageOne mengukur rata-rata waktu satu kali sort (ns) untuk satu algoritma.
func averageOne(f sortFunc, input []int, repeats int) int64 {
	if len(input) == 0 || repeats < 1 {
		return 0
	}
	minV, maxV := minMax(input)
	inner := chooseInner(len(input), maxV-minV+1)
	sink = f(input) // pemanasan
	var total int64
	for t := 0; t < repeats; t++ {
		total += runBatch(f, input, inner)
	}
	return total / (int64(repeats) * int64(inner))
}

// averageNS mengukur iteratif dan rekursif pada input yang sama.
// Urutan keduanya ditukar tiap percobaan supaya tidak ada yang selalu diuntungkan
// (cache CPU, GC, pemanasan).
func averageNS(input []int, repeats int) (int64, int64) {
	if len(input) == 0 || repeats < 1 {
		return 0, 0
	}
	minV, maxV := minMax(input)
	inner := chooseInner(len(input), maxV-minV+1)
	sink = countingSortIterative(input) // pemanasan
	sink = countingSortRecursive(input)
	var totalI, totalR int64
	for t := 0; t < repeats; t++ {
		if t%2 == 0 {
			totalI += runBatch(countingSortIterative, input, inner)
			totalR += runBatch(countingSortRecursive, input, inner)
		} else {
			totalR += runBatch(countingSortRecursive, input, inner)
			totalI += runBatch(countingSortIterative, input, inner)
		}
	}
	div := int64(repeats) * int64(inner)
	return totalI / div, totalR / div
}

func ratio(base, other int64) float64 {
	if base <= 0 {
		return 0
	}
	return float64(other) / float64(base)
}

// perUnit = waktu dibagi (n + k). Kalau nilainya kira-kira konstan ketika n membesar,
// berarti waktu tumbuh linear terhadap n + k, yaitu Θ(n + k).
func perUnit(ns int64, n, k int) float64 {
	if n+k <= 0 {
		return 0
	}
	return float64(ns) / float64(n+k)
}

// ---------------------------------------------------------------------------
// Menu 3: benchmark iteratif vs rekursif pada data asli (atribut N)
// ---------------------------------------------------------------------------

func runBenchmark(reader *bufio.Reader, values []int) {
	fmt.Printf("\nDataset memiliki %d baris. Benchmark menggunakan ukuran input bertahap.\n", len(values))
	fmt.Println("Tiap ukuran diukur berulang kali lalu dirata-rata untuk mengurangi noise.")
	sizes := []int{1, 10, 20, 50, 100, 250, 500, 1000, 1500, len(values)}
	repeats := readInt(reader, "Jumlah pengulangan per ukuran (default 100, masukkan 0 untuk default): ")
	if repeats <= 0 {
		repeats = 100
	}
	if repeats > 1000 {
		repeats = 1000
	}

	results := make([]BenchmarkResult, 0, len(sizes))
	for _, n := range sizes {
		if n > len(values) {
			continue
		}
		if len(results) > 0 && results[len(results)-1].N == n {
			continue
		}
		input := values[:n]
		minV, maxV := minMax(input)
		ti, tr := averageNS(input, repeats)
		results = append(results, BenchmarkResult{N: n, K: maxV - minV + 1, IterativeNS: ti, RecursiveNS: tr})
	}

	fmt.Println("\nTABEL PERBANDINGAN RUNNING TIME (rata-rata)")
	fmt.Printf("%-8s %-8s %-15s %-15s %-8s %-14s %-14s\n", "n", "k", "Iteratif (ns)", "Rekursif (ns)", "Rasio", "Iter/(n+k)", "Rek/(n+k)")
	labels := make([]string, len(results))
	itSeries := make([]int64, len(results))
	reSeries := make([]int64, len(results))
	for i, r := range results {
		fmt.Printf("%-8d %-8d %-15d %-15d %-8.2f %-14.2f %-14.2f\n", r.N, r.K, r.IterativeNS, r.RecursiveNS,
			ratio(r.IterativeNS, r.RecursiveNS), perUnit(r.IterativeNS, r.N, r.K), perUnit(r.RecursiveNS, r.N, r.K))
		labels[i] = fmt.Sprintf("n=%d", r.N)
		itSeries[i] = r.IterativeNS
		reSeries[i] = r.RecursiveNS
	}
	fmt.Println("Kolom Iter/(n+k) dan Rek/(n+k) = ns per satuan (n+k). Jika kira-kira konstan, waktu tumbuh linear: Θ(n+k).")

	fmt.Println()
	printBarChart("GRAFIK RUNNING TIME: ITERATIF vs REKURSIF", labels, itSeries, reSeries)

	if err := saveBenchmarkCSV("output/benchmark_results.csv", results); err != nil {
		fmt.Println("Gagal menyimpan CSV:", err)
	}
	if err := saveBenchmarkMarkdown("output/benchmark_table.md", results); err != nil {
		fmt.Println("Gagal menyimpan tabel markdown:", err)
	}
	xs := make([]float64, len(results))
	ys1 := make([]float64, len(results))
	ys2 := make([]float64, len(results))
	for i, r := range results {
		xs[i] = float64(r.N)
		ys1[i] = float64(r.IterativeNS)
		ys2[i] = float64(r.RecursiveNS)
	}
	err := writeLineChartSVG("output/benchmark_chart.svg", "Perbandingan Running Time Counting Sort (atribut N)",
		"Ukuran input n (skala log)", "Running time rata-rata (ns, skala log)", xs,
		[]chartSeries{
			{Name: "Iteratif", Color: "#1769aa", Ys: ys1},
			{Name: "Rekursif", Color: "#d35400", Ys: ys2},
		}, true, true)
	if err != nil {
		fmt.Println("Gagal membuat grafik:", err)
	}
	fmt.Println("\nFile hasil: output/benchmark_results.csv, output/benchmark_table.md, output/benchmark_chart.svg")
}

func saveBenchmarkCSV(path string, results []BenchmarkResult) error {
	var b textBuilder
	b.WriteString("input_size_n,k_aktual,iterative_average_ns,recursive_average_ns,iterative_ns_per_n_plus_k,recursive_ns_per_n_plus_k\n")
	for _, r := range results {
		b.Printf("%d,%d,%d,%d,%.3f,%.3f\n", r.N, r.K, r.IterativeNS, r.RecursiveNS, perUnit(r.IterativeNS, r.N, r.K), perUnit(r.RecursiveNS, r.N, r.K))
	}
	return writeFile(path, b.Bytes())
}

func saveBenchmarkMarkdown(path string, results []BenchmarkResult) error {
	var b textBuilder
	b.WriteString("| Input size (n) | k aktual | Iteratif (ns) | Rekursif (ns) | Rasio rek/iter | Iter/(n+k) | Rek/(n+k) |\n")
	b.WriteString("|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range results {
		b.Printf("| %d | %d | %d | %d | %.2f | %.2f | %.2f |\n", r.N, r.K, r.IterativeNS, r.RecursiveNS,
			ratio(r.IterativeNS, r.RecursiveNS), perUnit(r.IterativeNS, r.N, r.K), perUnit(r.RecursiveNS, r.N, r.K))
	}
	return writeFile(path, b.Bytes())
}

// ---------------------------------------------------------------------------
// Menu 4: pengaruh rentang k terhadap waktu dan memori (data sintetis)
// ---------------------------------------------------------------------------

func runRangeAnalysis(reader *bufio.Reader, values []int) {
	fmt.Println("\nANALISIS PENGARUH RENTANG k TERHADAP WAKTU DAN MEMORI")
	fmt.Println("Data sintetis: n bilangan acak pada rentang [0, k-1] (generator acak buatan sendiri).")
	fmt.Println("n dibuat tetap, k divariasikan dari kecil sampai jauh lebih besar dari n.")
	repeats := readInt(reader, "Jumlah pengulangan per kombinasi (default 20, masukkan 0 untuk default): ")
	if repeats <= 0 {
		repeats = 20
	}
	if repeats > 200 {
		repeats = 200
	}

	ns := []int{500, len(values)}
	if len(values) <= 500 {
		ns = []int{len(values)}
	}
	ks := []int{10, 50, 141, 500, 1000, 5000, 10000, 100000, 1000000}

	all := make([]RangeResult, 0, len(ns)*len(ks))
	for _, n := range ns {
		fmt.Printf("\nn = %d\n", n)
		fmt.Printf("%-9s %-12s %-12s %-12s %-14s %-14s %-9s\n", "k", "Mem count", "Mem total", "Depth rek.", "Iteratif (ns)", "Rekursif (ns)", "Rasio")
		labels := make([]string, 0, len(ks))
		itSeries := make([]int64, 0, len(ks))
		reSeries := make([]int64, 0, len(ks))
		for _, k := range ks {
			data := generateData(n, k, 20260101)
			minV, maxV := minMax(data)
			realK := maxV - minV + 1
			ti, tr := averageNS(data, repeats)
			r := RangeResult{
				N:           n,
				K:           realK,
				CountBytes:  int64(realK) * 8,
				ResultBytes: int64(n) * 8,
				RecDepth:    recursionDepth(n, realK, maxFrequency(data)),
				IterativeNS: ti,
				RecursiveNS: tr,
			}
			r.TotalBytes = r.CountBytes + r.ResultBytes
			all = append(all, r)
			fmt.Printf("%-9d %-12s %-12s %-12d %-14d %-14d %-9.2f\n", r.K, formatBytes(r.CountBytes), formatBytes(r.TotalBytes), r.RecDepth, r.IterativeNS, r.RecursiveNS, ratio(r.IterativeNS, r.RecursiveNS))
			labels = append(labels, fmt.Sprintf("k=%d", r.K))
			itSeries = append(itSeries, ti)
			reSeries = append(reSeries, tr)
		}
		fmt.Println()
		printBarChart(fmt.Sprintf("GRAFIK RUNNING TIME TERHADAP k (n = %d)", n), labels, itSeries, reSeries)
	}
	fmt.Println("\nCatatan:")
	fmt.Println("- Mem count = k x 8 byte (array frekuensi). Mem total = count + array hasil (n x 8 byte).")
	fmt.Println("- Depth rek. = batas atas kedalaman pemanggilan rekursif (divide and conquer), sekitar log2(n) + log2(k).")
	fmt.Println("- Ukuran di atas adalah estimasi dari ukuran array (int = 8 byte di 64-bit), belum termasuk overhead runtime.")

	if err := saveRangeCSV("output/range_results.csv", all); err != nil {
		fmt.Println("Gagal menyimpan CSV:", err)
	}
	if err := saveRangeMarkdown("output/range_table.md", all); err != nil {
		fmt.Println("Gagal menyimpan tabel markdown:", err)
	}
	if err := saveRangeCharts(all, ns, ks); err != nil {
		fmt.Println("Gagal membuat grafik:", err)
	}
	fmt.Println("\nFile hasil: output/range_results.csv, output/range_table.md, output/range_time_chart.svg, output/range_memory_chart.svg")
}

func saveRangeCSV(path string, results []RangeResult) error {
	var b textBuilder
	b.WriteString("n,k,count_bytes,result_bytes,total_bytes,recursion_depth,iterative_average_ns,recursive_average_ns\n")
	for _, r := range results {
		b.Printf("%d,%d,%d,%d,%d,%d,%d,%d\n", r.N, r.K, r.CountBytes, r.ResultBytes, r.TotalBytes, r.RecDepth, r.IterativeNS, r.RecursiveNS)
	}
	return writeFile(path, b.Bytes())
}

func saveRangeMarkdown(path string, results []RangeResult) error {
	var b textBuilder
	b.WriteString("| n | k | Memori count | Memori total | Depth rekursi | Iteratif (ns) | Rekursif (ns) | Rasio rek/iter |\n")
	b.WriteString("|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range results {
		b.Printf("| %d | %d | %s | %s | %d | %d | %d | %.2f |\n", r.N, r.K, formatBytes(r.CountBytes), formatBytes(r.TotalBytes), r.RecDepth, r.IterativeNS, r.RecursiveNS, ratio(r.IterativeNS, r.RecursiveNS))
	}
	return writeFile(path, b.Bytes())
}

func saveRangeCharts(all []RangeResult, ns, ks []int) error {
	xs := make([]float64, len(ks))
	for i, k := range ks {
		xs[i] = float64(k)
	}
	iterColors := []string{"#1769aa", "#0b3d63"}
	recColors := []string{"#d35400", "#8e3a00"}
	dashes := []string{"", "7 4"}

	var timeSeries, memSeries []chartSeries
	for idx, n := range ns {
		var iter, rec, total []float64
		for _, r := range all {
			if r.N != n {
				continue
			}
			iter = append(iter, float64(r.IterativeNS))
			rec = append(rec, float64(r.RecursiveNS))
			total = append(total, float64(r.TotalBytes))
		}
		ci := idx % len(iterColors)
		timeSeries = append(timeSeries,
			chartSeries{Name: fmt.Sprintf("Iteratif (n=%d)", n), Color: iterColors[ci], Dash: dashes[ci], Ys: iter},
			chartSeries{Name: fmt.Sprintf("Rekursif (n=%d)", n), Color: recColors[ci], Dash: dashes[ci], Ys: rec},
		)
		memSeries = append(memSeries, chartSeries{Name: fmt.Sprintf("Total count+hasil (n=%d)", n), Color: iterColors[ci], Dash: dashes[ci], Ys: total})
	}
	// Array count hanya bergantung pada k, jadi cukup satu garis.
	var countOnly []float64
	for _, k := range ks {
		countOnly = append(countOnly, float64(k)*8)
	}
	memSeries = append(memSeries, chartSeries{Name: "Array count saja (k x 8 B)", Color: "#2e7d32", Dash: "2 3", Ys: countOnly})

	if err := writeLineChartSVG("output/range_time_chart.svg", "Pengaruh Rentang k terhadap Running Time",
		"Rentang nilai k (skala log)", "Running time rata-rata (ns, skala log)", xs, timeSeries, true, true); err != nil {
		return err
	}
	return writeLineChartSVG("output/range_memory_chart.svg", "Pengaruh Rentang k terhadap Memori (estimasi)",
		"Rentang nilai k (skala log)", "Memori (byte, skala log)", xs, memSeries, true, true)
}

// ---------------------------------------------------------------------------
// Menu 5: skenario data (terbaik / terburuk) pada n tetap
// ---------------------------------------------------------------------------

func reversed(a []int) []int {
	out := make([]int, len(a))
	for i, v := range a {
		out[len(a)-1-i] = v
	}
	return out
}

func constantData(n, value int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = value
	}
	return out
}

func runScenarioAnalysis(reader *bufio.Reader, values []int) {
	n := len(values)
	fmt.Println("\nUJI SKENARIO DATA (n tetap)")
	fmt.Println("Counting Sort tidak bergantung pada urutan awal data. Yang berpengaruh adalah k dan sebaran nilai.")
	repeats := readInt(reader, "Jumlah pengulangan per skenario (default 50, masukkan 0 untuk default): ")
	if repeats <= 0 {
		repeats = 50
	}
	if repeats > 500 {
		repeats = 500
	}

	ascending := countingSortIterative(values)
	type scenario struct {
		name string
		data []int
	}
	scenarios := []scenario{
		{"Data asli (acak)", values},
		{"Terurut naik", ascending},
		{"Terurut turun", reversed(ascending)},
		{"Semua nilai sama (k=1)", constantData(n, values[0])},
		{"k sangat besar (k=1.000.000)", generateData(n, 1000000, 20260101)},
	}

	results := make([]ScenarioResult, 0, len(scenarios))
	labels := make([]string, 0, len(scenarios))
	itSeries := make([]int64, 0, len(scenarios))
	reSeries := make([]int64, 0, len(scenarios))
	fmt.Printf("\n%-32s %-7s %-9s %-15s %-15s %-8s\n", "Skenario", "n", "k", "Iteratif (ns)", "Rekursif (ns)", "Rasio")
	for _, s := range scenarios {
		minV, maxV := minMax(s.data)
		ti, tr := averageNS(s.data, repeats)
		r := ScenarioResult{Name: s.name, N: len(s.data), K: maxV - minV + 1, IterativeNS: ti, RecursiveNS: tr}
		results = append(results, r)
		fmt.Printf("%-32s %-7d %-9d %-15d %-15d %-8.2f\n", r.Name, r.N, r.K, r.IterativeNS, r.RecursiveNS, ratio(ti, tr))
		labels = append(labels, s.name)
		itSeries = append(itSeries, ti)
		reSeries = append(reSeries, tr)
	}
	fmt.Println()
	printBarChart("GRAFIK RUNNING TIME PER SKENARIO", labels, itSeries, reSeries)

	var csv, md textBuilder
	csv.WriteString("scenario,n,k,iterative_average_ns,recursive_average_ns\n")
	md.WriteString("| Skenario | n | k | Iteratif (ns) | Rekursif (ns) | Rasio rek/iter |\n|---|---:|---:|---:|---:|---:|\n")
	for _, r := range results {
		csv.Printf("%s,%d,%d,%d,%d\n", r.Name, r.N, r.K, r.IterativeNS, r.RecursiveNS)
		md.Printf("| %s | %d | %d | %d | %d | %.2f |\n", r.Name, r.N, r.K, r.IterativeNS, r.RecursiveNS, ratio(r.IterativeNS, r.RecursiveNS))
	}
	if err := writeFile("output/scenario_results.csv", csv.Bytes()); err != nil {
		fmt.Println("Gagal menyimpan CSV:", err)
	}
	if err := writeFile("output/scenario_table.md", md.Bytes()); err != nil {
		fmt.Println("Gagal menyimpan tabel markdown:", err)
	}
	fmt.Println("\nFile hasil: output/scenario_results.csv, output/scenario_table.md")
}
