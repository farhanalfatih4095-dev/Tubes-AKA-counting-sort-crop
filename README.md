# Counting Sort pada Crop Recommendation Dataset

Aplikasi terminal Go untuk membandingkan Counting Sort iteratif dan rekursif pada atribut `N` (Nitrogen), serta menganalisis pengaruh rentang nilai `k` terhadap waktu dan memori.

## Dataset

File: `dataset/Crop_recommendation.csv`  
Jumlah baris: 2.200  
Kolom: N, P, K, temperature, humidity, ph, rainfall, label.  
Rentang aktual atribut N: minimum 0, maksimum 140, sehingga rentang nilai `k = 141`.

## Persyaratan

- Go 1.20 atau lebih baru.
- Tidak membutuhkan library pihak ketiga.

## Aturan library

Semua komponen pendukung dibuat sendiri di `util.go`:

| Kebutuhan | Dibuat sendiri | Pengganti library |
|---|---|---|
| Parser CSV | `splitLines`, `parseCSVLine` | `encoding/csv` |
| String ke integer | `atoi` | `strconv` |
| Trim spasi | `trimSpace` | `strings` |
| Menyusun teks (SVG, CSV) | `textBuilder`, `joinStrings` | `strings.Builder` |
| Banding slice | `equalSlice` | `reflect` |
| Logaritma (sumbu grafik log) | `ln`, `log10` | `math` |
| Data acak | `rng` (LCG) | `math/rand` |
| Grafik | `chart.go` (menulis SVG langsung) | library chart |

Package standar yang tetap dipakai hanya untuk hal non-algoritmik: `fmt` (cetak teks), `os` (baca/tulis file), `bufio` (baca input terminal), `time` (stopwatch). Package `testing` dipakai hanya untuk unit test. Tidak ada library untuk sorting.

## Menjalankan aplikasi

Buka terminal pada folder proyek, lalu jalankan:

```bash
go run .
```

Atau build executable:

```bash
go build -o counting-sort-crop.exe .
./counting-sort-crop.exe
```

Pada Windows PowerShell:

```powershell
go build -o counting-sort-crop.exe .
.\counting-sort-crop.exe
```

Menjalankan unit test:

```bash
go test ./...
```

## Menu aplikasi

1. Counting Sort Iteratif: meminta ukuran input, mengurutkan N, menampilkan waktu rata-rata dan cuplikan hasil.
2. Counting Sort Rekursif: sama seperti menu 1 dengan implementasi rekursif.
3. Benchmark: membandingkan waktu rata-rata kedua algoritma pada n = 1, 10, 20, 50, 100, 250, 500, 1000, 1500, dan seluruh data (data asli). Menampilkan tabel, kolom waktu per satuan (n+k) untuk memeriksa pertumbuhan linear, dan grafik batang di terminal. Hasil disimpan ke `output/benchmark_results.csv`, `output/benchmark_table.md`, dan `output/benchmark_chart.svg`.
4. Analisis k: memakai data sintetis dengan n tetap (500 dan 2.200) dan k = 10 sampai 1.000.000. Menampilkan memori array count, memori total, estimasi kedalaman rekursi, waktu kedua algoritma, dan grafik di terminal. Hasil disimpan ke `output/range_results.csv`, `output/range_table.md`, `output/range_time_chart.svg`, dan `output/range_memory_chart.svg`.
5. Uji skenario: n tetap pada data asli, terurut naik, terurut turun, semua nilai sama (k = 1), dan k sangat besar (k = 1.000.000). Hasil disimpan ke `output/scenario_results.csv` dan `output/scenario_table.md`.

Setiap menu perbandingan menampilkan tabel dan grafik langsung di terminal (skala log, `#` = iteratif, `=` = rekursif), serta menyimpan grafik SVG ke folder `output/`.

## Catatan implementasi

Kedua versi adalah Counting Sort untuk integer (varian histogram: hitung frekuensi lalu tulis ulang nilai sesuai frekuensinya).

Versi rekursif memakai pola divide and conquer: rentang indeks input, rentang indeks array count, dan jumlah pengulangan nilai masing-masing dibelah dua secara rekursif. Relasi rekurensinya T(n) = 2T(n/2) + Θ(1) sehingga total waktu Θ(n + k), dengan kedalaman stack hanya O(log n + log k). Rekursi linear biasa (T(n) = T(n-1) + Θ(1)) sengaja tidak dipakai karena kedalamannya n + k dan membuat stack sangat besar pada k besar. Pencarian minimum dan maksimum dilakukan dengan loop pada kedua versi agar tahap praproses sama.

Pengukuran waktu:

- Satu kali sort pada input kecil hanya puluhan nanodetik, lebih kecil dari resolusi timer. Karena itu tiap pengukuran menjalankan sort berkali-kali (`chooseInner`), lalu total waktunya dibagi jumlah pemanggilan.
- Urutan iteratif dan rekursif ditukar tiap percobaan untuk mengurangi bias pemanasan dan cache.
- Hasil bergantung pada komputer, sistem operasi, versi Go, dan beban saat pengujian. Jalankan beberapa kali pada kondisi komputer yang relatif sama.

Memori pada analisis k adalah estimasi dari ukuran array (satu `int` = 8 byte pada 64-bit): array count `k x 8` byte dan array hasil `n x 8` byte. Kedalaman rekursi dihitung sebagai batas atas `max(⌈log2 n⌉ + 1, ⌈log2 k⌉ + ⌈log2 f⌉ + 2)` frame, dengan f frekuensi terbesar satu nilai. Overhead runtime Go tidak dihitung.
