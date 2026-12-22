package main

// util.go berisi fungsi bantu BUATAN SENDIRI sebagai pengganti library siap pakai:
//   - trimSpace      menggantikan strings.TrimSpace
//   - atoi           menggantikan strconv.Atoi
//   - splitLines     menggantikan strings.Split / bufio.Scanner untuk baris
//   - parseCSVLine   menggantikan encoding/csv
//   - textBuilder    menggantikan strings.Builder
//   - joinStrings    menggantikan strings.Join
//   - equalSlice     menggantikan reflect.DeepEqual
//   - ln, log10      menggantikan math.Log / math.Log10
//   - rng            menggantikan math/rand
//
// Package yang tetap dipakai hanya fmt (cetak/format teks), os (baca/tulis file),
// bufio (baca input terminal), dan time (stopwatch). Tidak ada satu pun yang dipakai
// untuk proses sorting atau logika algoritma.

import (
	"fmt"
	"os"
)

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

// trimSpace membuang spasi/tab/newline di awal dan akhir string.
func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

// atoi mengubah string menjadi int. Mendukung tanda + dan -.
// Mengembalikan ok=false jika string kosong, mengandung karakter non-digit,
// atau terlalu besar.
func atoi(s string) (int, bool) {
	s = trimSpace(s)
	if len(s) == 0 {
		return 0, false
	}
	i := 0
	negative := false
	if s[0] == '-' || s[0] == '+' {
		negative = s[0] == '-'
		i++
	}
	if i == len(s) {
		return 0, false
	}
	const limit = 1000000000000000 // batas aman supaya tidak overflow
	result := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		if result > limit {
			return 0, false
		}
		result = result*10 + int(c-'0')
	}
	if negative {
		result = -result
	}
	return result, true
}

// splitLines memecah teks menjadi baris. Mendukung \n maupun \r\n.
// Baris kosong di paling akhir tidak dimasukkan.
func splitLines(text string) []string {
	lines := make([]string, 0, 64)
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			end := i
			if end > start && text[end-1] == '\r' {
				end--
			}
			lines = append(lines, text[start:end])
			start = i + 1
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

// parseCSVLine memecah satu baris CSV menjadi kolom-kolom.
// Mendukung kolom yang dibungkus tanda kutip ("a,b") dan kutip ganda ("") di dalamnya.
func parseCSVLine(line string) []string {
	fields := make([]string, 0, 8)
	cur := make([]byte, 0, 32)
	inQuotes := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inQuotes {
			if c == '"' {
				if i+1 < len(line) && line[i+1] == '"' {
					cur = append(cur, '"')
					i++
				} else {
					inQuotes = false
				}
			} else {
				cur = append(cur, c)
			}
			continue
		}
		switch c {
		case '"':
			inQuotes = true
		case ',':
			fields = append(fields, string(cur))
			cur = cur[:0]
		default:
			cur = append(cur, c)
		}
	}
	fields = append(fields, string(cur))
	return fields
}

// textBuilder adalah pengganti strings.Builder berbasis []byte.
type textBuilder struct {
	buf []byte
}

func (b *textBuilder) WriteString(s string) {
	b.buf = append(b.buf, s...)
}

func (b *textBuilder) Printf(format string, args ...any) {
	b.buf = fmt.Appendf(b.buf, format, args...)
}

func (b *textBuilder) Bytes() []byte {
	return b.buf
}

func (b *textBuilder) String() string {
	return string(b.buf)
}

// joinStrings menyambung potongan string dengan pemisah.
func joinStrings(parts []string, sep string) string {
	var out []byte
	for i, p := range parts {
		if i > 0 {
			out = append(out, sep...)
		}
		out = append(out, p...)
	}
	return string(out)
}

// equalSlice membandingkan dua slice int elemen demi elemen.
func equalSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ln menghitung logaritma natural tanpa package math.
// Langkah: x dinormalisasi ke [1,2) dengan membagi/mengali 2, lalu dipakai deret
// ln(x) = 2*(y + y^3/3 + y^5/5 + ...) dengan y = (x-1)/(x+1).
func ln(x float64) float64 {
	if x <= 0 {
		return 0
	}
	const ln2 = 0.6931471805599453
	exp := 0
	for x >= 2 {
		x /= 2
		exp++
	}
	for x < 1 {
		x *= 2
		exp--
	}
	y := (x - 1) / (x + 1)
	y2 := y * y
	term := y
	sum := 0.0
	for i := 1; i <= 41; i += 2 {
		sum += term / float64(i)
		term *= y2
	}
	return 2*sum + float64(exp)*ln2
}

func log10(x float64) float64 {
	const ln10 = 2.302585092994046
	return ln(x) / ln10
}

// rng adalah pembangkit bilangan acak sederhana (Linear Congruential Generator 64-bit).
// Seed yang sama selalu menghasilkan urutan yang sama, jadi eksperimen bisa diulang.
type rng struct {
	state uint64
}

func newRNG(seed uint64) *rng {
	return &rng{state: seed}
}

func (r *rng) next() uint64 {
	r.state = r.state*6364136223846793005 + 1442695040888963407
	return r.state >> 11
}

// intn menghasilkan bilangan bulat acak pada rentang [0, n).
func (r *rng) intn(n int) int {
	return int(r.next() % uint64(n))
}

// generateData membuat n bilangan acak pada rentang [0, k-1].
// Elemen pertama dan terakhir dipaksa menjadi 0 dan k-1 supaya rentang aktual
// (maks - min + 1) tepat sama dengan k.
func generateData(n, k int, seed uint64) []int {
	r := newRNG(seed)
	data := make([]int, n)
	for i := range data {
		data[i] = r.intn(k)
	}
	if n >= 2 {
		data[0] = 0
		data[n-1] = k - 1
	}
	return data
}

func formatBytes(b int64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.2f MB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(b)/(1<<10))
	}
	return fmt.Sprintf("%d B", b)
}

// compact memendekkan angka untuk label grafik: 1500 -> 1.5K, 1000000 -> 1M.
func compact(v float64) string {
	switch {
	case v >= 1e9:
		return fmt.Sprintf("%.3gG", v/1e9)
	case v >= 1e6:
		return fmt.Sprintf("%.3gM", v/1e6)
	case v >= 1e3:
		return fmt.Sprintf("%.3gK", v/1e3)
	}
	return fmt.Sprintf("%.3g", v)
}

func dirOf(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[:i]
		}
	}
	return ""
}

// writeFile menulis file dan membuat folder tujuannya bila belum ada.
func writeFile(path string, data []byte) error {
	if d := dirOf(path); d != "" {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0644)
}
