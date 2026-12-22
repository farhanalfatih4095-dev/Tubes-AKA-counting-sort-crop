package main

import (
	"os"
	"testing"
)

// insertionSortRef adalah pembanding sederhana (hanya untuk tes, bukan bagian aplikasi).
func insertionSortRef(a []int) []int {
	out := append([]int(nil), a...)
	for i := 1; i < len(out); i++ {
		key := out[i]
		j := i - 1
		for j >= 0 && out[j] > key {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = key
	}
	return out
}

func checkBoth(t *testing.T, name string, input, want []int) {
	t.Helper()
	backup := append([]int(nil), input...)
	if got := countingSortIterative(input); !equalSlice(got, want) {
		t.Fatalf("%s iteratif: got %v, want %v", name, got, want)
	}
	if got := countingSortRecursive(input); !equalSlice(got, want) {
		t.Fatalf("%s rekursif: got %v, want %v", name, got, want)
	}
	if !equalSlice(input, backup) {
		t.Fatalf("%s: data input berubah, seharusnya tidak", name)
	}
}

func TestCountingSortBothVersions(t *testing.T) {
	checkBoth(t, "campuran", []int{5, -2, 3, 5, 0, -2, 1}, []int{-2, -2, 0, 1, 3, 5, 5})
}

func TestCountingSortEmptyAndSingle(t *testing.T) {
	checkBoth(t, "kosong", nil, []int{})
	checkBoth(t, "satu elemen", []int{7}, []int{7})
}

func TestCountingSortAllSame(t *testing.T) {
	checkBoth(t, "semua sama", []int{4, 4, 4, 4, 4}, []int{4, 4, 4, 4, 4})
}

func TestCountingSortAllNegative(t *testing.T) {
	checkBoth(t, "semua negatif", []int{-5, -1, -9, -1, -3}, []int{-9, -5, -3, -1, -1})
}

func TestCountingSortAlreadySortedAndReversed(t *testing.T) {
	checkBoth(t, "sudah urut", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5})
	checkBoth(t, "terbalik", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5})
}

func TestCountingSortLargeRange(t *testing.T) {
	checkBoth(t, "rentang besar", []int{100000, 0, 50000, 0}, []int{0, 0, 50000, 100000})
}

func TestCountingSortRandomAgainstReference(t *testing.T) {
	for _, k := range []int{1, 2, 10, 141, 1000} {
		data := generateData(300, k, 99)
		checkBoth(t, "acak", data, insertionSortRef(data))
	}
}

func TestCountingSortRealDataset(t *testing.T) {
	values, err := loadIntegerColumn(datasetPath, "N")
	if err != nil {
		t.Skipf("dataset tidak tersedia: %v", err)
	}
	if len(values) != 2200 {
		t.Fatalf("jumlah baris N = %d, seharusnya 2200", len(values))
	}
	minV, maxV := minMax(values)
	if minV != 0 || maxV != 140 {
		t.Fatalf("rentang N = [%d,%d], seharusnya [0,140]", minV, maxV)
	}
	want := insertionSortRef(values)
	checkBoth(t, "dataset penuh", values, want)
	for _, n := range []int{1, 10, 100, 1000} {
		checkBoth(t, "dataset sebagian", values[:n], insertionSortRef(values[:n]))
	}
}

func TestAtoi(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"0", 0, true}, {"42", 42, true}, {"-17", -17, true}, {"+8", 8, true},
		{"  99 \r\n", 99, true}, {"", 0, false}, {"-", 0, false}, {"12a", 0, false},
		{"3.5", 0, false}, {"abc", 0, false},
	}
	for _, c := range cases {
		got, ok := atoi(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("atoi(%q) = %d,%t; want %d,%t", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestTrimSpace(t *testing.T) {
	if got := trimSpace("  \tabc \r\n"); got != "abc" {
		t.Errorf("trimSpace = %q", got)
	}
	if got := trimSpace("   "); got != "" {
		t.Errorf("trimSpace spasi saja = %q", got)
	}
}

func TestSplitLines(t *testing.T) {
	got := splitLines("a\r\nb\nc")
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Errorf("splitLines = %q", got)
	}
	if got := splitLines("x\n"); len(got) != 1 {
		t.Errorf("splitLines trailing newline = %q", got)
	}
}

func TestParseCSVLine(t *testing.T) {
	got := parseCSVLine(`1,"a,b",c,"say ""hi""",`)
	want := []string{"1", "a,b", "c", `say "hi"`, ""}
	if len(got) != len(want) {
		t.Fatalf("parseCSVLine = %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("kolom %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestLn(t *testing.T) {
	cases := []struct{ x, want float64 }{
		{1, 0}, {2, 0.6931471805599453}, {10, 2.302585092994046}, {1000000, 13.815510557964274}, {0.5, -0.6931471805599453},
	}
	for _, c := range cases {
		got := ln(c.x)
		diff := got - c.want
		if diff < 0 {
			diff = -diff
		}
		if diff > 1e-9 {
			t.Errorf("ln(%v) = %v, want %v", c.x, got, c.want)
		}
	}
}

func TestGenerateDataRange(t *testing.T) {
	for _, k := range []int{2, 50, 1000} {
		data := generateData(200, k, 7)
		minV, maxV := minMax(data)
		if minV != 0 || maxV != k-1 {
			t.Errorf("k=%d: rentang [%d,%d], seharusnya [0,%d]", k, minV, maxV, k-1)
		}
	}
	a, b := generateData(50, 100, 5), generateData(50, 100, 5)
	if !equalSlice(a, b) {
		t.Error("seed yang sama harus menghasilkan data yang sama")
	}
}

func TestCeilLog2(t *testing.T) {
	cases := []struct{ in, want int }{{1, 0}, {2, 1}, {3, 2}, {4, 2}, {5, 3}, {500, 9}, {1000000, 20}}
	for _, c := range cases {
		if got := ceilLog2(c.in); got != c.want {
			t.Errorf("ceilLog2(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestRecursionDepth(t *testing.T) {
	// n=500 -> 9+1 = 10 ; k=10 -> 4+1, f=60 -> 6+1 => 12
	if got := recursionDepth(500, 10, 60); got != 12 {
		t.Errorf("depth = %d, want 12", got)
	}
	// k = 1.000.000 -> 20+1, f=3 -> 2+1 => 24
	if got := recursionDepth(500, 1000000, 3); got != 24 {
		t.Errorf("depth = %d, want 24", got)
	}
	if got := maxFrequency([]int{1, 2, 2, 3, 2, 1}); got != 3 {
		t.Errorf("maxFrequency = %d, want 3", got)
	}
}

// Rekursi divide-and-conquer harus aman untuk data sangat besar dan rentang sangat besar
// karena kedalamannya hanya O(log n + log k).
func TestRecursiveHandlesHugeInputs(t *testing.T) {
	big := generateData(200000, 1000, 3)
	if got := countingSortRecursive(big); !isSorted(got) || len(got) != len(big) {
		t.Fatal("rekursif gagal pada n besar")
	}
	wide := generateData(100, 5000000, 3)
	if got := countingSortRecursive(wide); !isSorted(got) || len(got) != len(wide) {
		t.Fatal("rekursif gagal pada k besar")
	}
	same := constantData(100000, 42)
	if got := countingSortRecursive(same); !isSorted(got) || len(got) != len(same) {
		t.Fatal("rekursif gagal pada frekuensi besar")
	}
}

func TestRecursiveMatchesIterative(t *testing.T) {
	for _, k := range []int{1, 7, 141, 5000} {
		for _, n := range []int{1, 2, 3, 17, 1000} {
			data := generateData(n, k, uint64(n*31+k))
			if !equalSlice(countingSortIterative(data), countingSortRecursive(data)) {
				t.Fatalf("hasil berbeda untuk n=%d k=%d", n, k)
			}
		}
	}
}

func TestChartWritesValidSVG(t *testing.T) {
	dir, err := os.MkdirTemp("", "chart")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := dir + "/x.svg"
	err = writeLineChartSVG(path, "Uji & Tes", "x", "y", []float64{1, 10, 100},
		[]chartSeries{{Name: "a", Color: "#000", Ys: []float64{5, 50, 500}}}, true, true)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if len(s) < 20 || s[:4] != "<svg" || s[len(s)-6:] != "</svg>" {
		t.Errorf("SVG tidak valid: %q", s)
	}
}
