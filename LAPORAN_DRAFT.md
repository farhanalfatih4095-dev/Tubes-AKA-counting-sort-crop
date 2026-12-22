# ANALISIS PERBANDINGAN COUNTING SORT ITERATIF DAN REKURSIF PADA ATRIBUT NITROGEN (N) CROP RECOMMENDATION DATASET

## Identitas Kelompok

Nama anggota: Farhan Alfatih (103052500079), Kesya Verlita Melati (103052500060)  
Kelas: DS-49-02  
Mata kuliah: Analisis Kompleksitas Algoritma  
Semester: Ganjil 2026/2027

> **Petunjuk pengisian (hapus bagian ini sebelum dikumpulkan).** Jalankan aplikasi di komputer kalian sendiri (`go run .`), lalu pilih menu 3, 4, dan 5. Salin isi `output/benchmark_table.md` ke Bagian 5.1, `output/scenario_table.md` ke Bagian 5.2, dan `output/range_table.md` ke Bagian 6. Sisipkan grafik SVG dari folder `output/`. Semua teks bertanda `[...]` harus diisi dari hasil run kalian. Kalimat analisis menjelaskan pola yang diharapkan secara teori; cocokkan dengan angka kalian dan ubah bila hasilnya berbeda.

## 1. Deskripsi Studi Kasus

Studi kasus menggunakan Crop Recommendation Dataset yang berisi informasi unsur hara tanah dan kondisi lingkungan untuk rekomendasi tanaman. Dataset yang disertakan memiliki 2.200 baris dan delapan kolom, yaitu N, P, K, temperature, humidity, ph, rainfall, dan label. Penelitian ini memilih atribut N (Nitrogen) karena bertipe integer dan memiliki rentang terbatas.

Berdasarkan pemeriksaan file CSV, nilai N minimum adalah 0 dan maksimum 140. Dengan demikian, banyak kemungkinan nilai dalam rentang tersebut adalah k = 140 - 0 + 1 = 141. Tujuan pengurutan adalah menyusun nilai nitrogen dari yang terkecil hingga terbesar.

Selain pengurutan atribut N, penelitian ini juga menganalisis pengaruh besar rentang k terhadap kebutuhan memori dan waktu eksekusi. Karena atribut N hanya punya k = 141, analisis tersebut memakai data sintetis dengan jumlah data tetap dan k yang divariasikan dari 10 sampai 1.000.000.

## 2. Algoritma yang Digunakan

### 2.1 Counting Sort Iteratif

Counting Sort tidak membandingkan setiap pasangan elemen. Algoritma menghitung frekuensi kemunculan setiap nilai ke dalam array penghitung, kemudian menyusun kembali nilai berdasarkan frekuensinya. Offset nilai minimum dipakai agar nilai negatif tetap bisa diurutkan.

Tahapan:
1. Membaca data integer dan menentukan nilai minimum serta maksimum.
2. Menghitung rentang k = maksimum - minimum + 1.
3. Membuat array count dengan panjang k.
4. Melakukan traversal data dan menambah count[nilai - minimum].
5. Menelusuri array count dari indeks terkecil hingga terbesar dan menuliskan setiap nilai sesuai frekuensinya.

Pseudocode:

```text
COUNTING-SORT-ITERATIF(A)
    jika A kosong, kembalikan array kosong
    min = nilai minimum A
    max = nilai maksimum A
    buat count[0 .. max-min] berisi 0
    untuk setiap x dalam A:
        count[x-min] = count[x-min] + 1
    hasil = array kosong
    untuk i dari 0 sampai max-min:
        ulangi count[i] kali:
            tambahkan i+min ke hasil
    kembalikan hasil
```

### 2.2 Counting Sort Rekursif (Divide and Conquer)

Versi rekursif mempertahankan prinsip Counting Sort yang sama, tetapi setiap loop diganti rekursi yang **membelah rentang menjadi dua bagian**. Ada tiga fungsi rekursif:

1. `COUNT-REKURSIF` membelah rentang indeks input dan menambah `count` pada kasus dasar satu elemen.
2. `TULIS-REKURSIF` membelah rentang indeks array `count`, menulis dari bagian kiri lalu kanan sehingga hasil tetap terurut menaik.
3. `TAMBAH-REKURSIF` membelah jumlah pengulangan sebuah nilai untuk menambahkannya ke hasil.

Pseudocode:

```text
COUNTING-SORT-REKURSIF(A)
    jika A kosong, kembalikan array kosong
    min = nilai minimum A, max = nilai maksimum A
    buat count[0 .. max-min] berisi 0
    COUNT-REKURSIF(A, 0, panjang A, min, count)
    hasil = array kosong
    TULIS-REKURSIF(count, 0, panjang count, min, hasil)
    kembalikan hasil

COUNT-REKURSIF(A, lo, hi, min, count)
    jika hi - lo <= 0, selesai
    jika hi - lo == 1:
        count[A[lo]-min] = count[A[lo]-min] + 1
        selesai
    mid = lo + (hi - lo) / 2
    COUNT-REKURSIF(A, lo, mid, min, count)
    COUNT-REKURSIF(A, mid, hi, min, count)

TULIS-REKURSIF(count, lo, hi, min, hasil)
    jika hi - lo <= 0, selesai
    jika hi - lo == 1:
        TAMBAH-REKURSIF(lo + min, count[lo], hasil)
        selesai
    mid = lo + (hi - lo) / 2
    TULIS-REKURSIF(count, lo, mid, min, hasil)
    TULIS-REKURSIF(count, mid, hi, min, hasil)

TAMBAH-REKURSIF(nilai, kali, hasil)
    jika kali <= 0, selesai
    jika kali == 1:
        tambahkan nilai ke hasil
        selesai
    setengah = kali / 2
    TAMBAH-REKURSIF(nilai, setengah, hasil)
    TAMBAH-REKURSIF(nilai, kali - setengah, hasil)
```

Pencarian nilai minimum dan maksimum dilakukan dengan loop pada kedua versi agar tahap praproses sama dan perbandingan hanya menyoroti perbedaan iterasi dan rekursi.

### 2.3 Alasan Pemilihan

**Pemilihan Counting Sort.** Counting Sort sesuai untuk atribut N karena datanya berupa integer dan rentang nilainya terbatas. Untuk atribut N, k aktual adalah 141, jauh lebih kecil daripada n = 2.200, sehingga array frekuensi kecil dan waktu hampir linear.

**Pemilihan pola rekursi.** Cara paling sederhana membuat versi rekursif adalah mengganti loop dengan rekursi linear: memproses satu elemen lalu memanggil diri sendiri untuk sisanya, yaitu T(n) = T(n-1) + Θ(1). Pola ini memiliki kedalaman n (tahap hitung) dan k (tahap tulis), sehingga pada k sangat besar stack ikut membengkak dan waktu melonjak. Karena itu dipilih pola divide and conquer yang kedalamannya hanya logaritmik. Dengan pola ini kerja total tetap Θ(n + k), tetapi stack hanya O(log n + log k). Jadi rekursi dipakai dengan cara yang efisien dari sisi memori dan aman untuk ukuran besar.

## 3. Analisis Kompleksitas Teoretis

Misalkan n adalah jumlah elemen input dan k adalah rentang nilai (maksimum - minimum + 1).

### 3.1 Waktu algoritma iteratif

| Tahap | Biaya |
|---|---:|
| Mencari minimum dan maksimum | Θ(n) |
| Menghitung frekuensi (satu loop n kali) | Θ(n) |
| Menelusuri array count (satu loop k kali) | Θ(k) |
| Menulis seluruh hasil (total n penambahan) | Θ(n) |
| **Total** | **Θ(n + k)** |

Tidak ada kasus terbaik atau terburuk yang berbeda secara asimtotik, karena algoritma tidak bergantung pada urutan awal data. Yang menentukan hanyalah n dan k.

### 3.2 Waktu algoritma rekursif

**Tahap hitung.** Misalkan C(n) adalah biaya `COUNT-REKURSIF` pada n elemen. Masalah dibelah menjadi dua bagian berukuran n/2, dan penggabungannya tidak memerlukan kerja tambahan (hanya penjumlahan konstanta):

```text
C(n) = 2 C(n/2) + Θ(1)        untuk n > 1
C(1) = Θ(1)
```

*Pohon rekursi.* Pada level ke-i terdapat 2^i simpul yang masing-masing berbiaya c. Tinggi pohon ⌈log2 n⌉. Jumlah seluruh simpul = 1 + 2 + 4 + ... + 2^⌈log2 n⌉ ≈ 2n - 1, sehingga C(n) ≈ (2n - 1)·c = Θ(n).

*Teorema Master.* a = 2, b = 2, f(n) = Θ(1). Karena n^(log_b a) = n^1 = n dan f(n) = O(n^(1-ε)) untuk ε = 1, berlaku kasus 1, sehingga C(n) = Θ(n).

**Tahap tulis.** `TULIS-REKURSIF` membelah indeks array count dengan pola yang sama: W(k) = 2W(k/2) + Θ(1) = Θ(k). Di setiap daun (satu indeks nilai) dipanggil `TAMBAH-REKURSIF` dengan f pengulangan, yaitu A(f) = 2A(f/2) + Θ(1) = Θ(f). Jumlah seluruh f sama dengan n (setiap elemen input menjadi satu daun penambahan), sehingga total tahap tulis = Θ(k + n).

**Total.** Θ(n) + Θ(k) + Θ(n) = **Θ(n + k)**. Kelas asimtotik rekursif sama dengan iteratif. Perbedaan hanya pada konstanta: versi rekursif melakukan sekitar 2n - 1 pemanggilan fungsi pada tahap hitung, sedangkan versi iteratif hanya satu loop n kali. Setiap pemanggilan membawa biaya membuat stack frame, sehingga versi rekursif lebih lambat dengan faktor konstan.

*Perbandingan dengan rekursi linear.* Jika loop diganti rekursi linear, rekurensinya T(n) = T(n-1) + Θ(1). Dengan substitusi berulang: T(n) = T(n-2) + 2c = ... = T(1) + (n-1)c = Θ(n). Kelas waktunya sama (Θ(n)), tetapi kedalaman rekursinya n, bukan log n. Inilah alasan pola divide and conquer dipilih.

### 3.3 Ruang

| Komponen | Iteratif | Rekursif |
|---|---:|---:|
| Array count | Θ(k) | Θ(k) |
| Array hasil | Θ(n) | Θ(n) |
| Stack pemanggilan | O(1) | O(log n + log k + log f) |
| **Total** | **Θ(n + k)** | **Θ(n + k)** |

Kedalaman maksimum rekursi adalah ⌈log2 n⌉ + 1 pada tahap hitung, dan ⌈log2 k⌉ + 1 ditambah ⌈log2 f⌉ + 1 pada tahap tulis, dengan f adalah frekuensi terbesar satu nilai. Misalnya untuk k = 1.000.000, kedalamannya hanya sekitar 23 frame. Stack karenanya tidak mendominasi memori, dan dominasi memori tetap ada pada array count dan array hasil.

### 3.4 Pengaruh k secara teori

- Memori array count bertumbuh linear terhadap k, yaitu k x 8 byte pada sistem 64-bit, dan tidak bergantung pada n.
- Waktu mengandung suku Θ(k) untuk menelusuri array count, sehingga pengaruh k baru terlihat ketika k sebanding atau lebih besar daripada n.
- Bila k jauh lebih kecil daripada n (kasus atribut N: 141 dibanding 2.200), suku Θ(n) mendominasi dan Counting Sort sangat efisien.
- Bila k jauh lebih besar daripada n, suku Θ(k) dan memori array count mendominasi. Sebagian besar sel array count berisi nol sehingga memori terbuang.

## 4. Implementasi Aplikasi

Aplikasi dibuat menggunakan Go dan berjalan melalui terminal. Fitur aplikasi:

1. Antar muka utama berupa menu terminal.
2. Pengguna memilih algoritma iteratif atau rekursif (menu 1 dan 2).
3. Pengguna menentukan input size (1 sampai 2.200).
4. Hasil berupa tabel perbandingan running time iteratif vs rekursif (menu 3), disertai kolom waktu per satuan (n+k).
5. Visualisasi grafik running time: grafik batang langsung di terminal serta grafik garis SVG yang disimpan ke folder `output/`.
6. Analisis pengaruh k terhadap waktu dan memori (menu 4) dan uji skenario data (menu 5).

**Pembatasan library.** Seluruh komponen pendukung dibuat sendiri tanpa library siap pakai.

| Kebutuhan | Implementasi sendiri | Menggantikan |
|---|---|---|
| Parser CSV | `splitLines`, `parseCSVLine` | `encoding/csv` |
| String ke integer | `atoi` | `strconv` |
| Trim spasi | `trimSpace` | `strings` |
| Penyusun teks SVG/CSV | `textBuilder`, `joinStrings` | `strings.Builder` |
| Pembanding slice | `equalSlice` | `reflect` |
| Logaritma untuk sumbu log | `ln`, `log10` | `math` |
| Data acak sintetis | `rng` (Linear Congruential Generator) | `math/rand` |
| Grafik | `chart.go` menulis SVG dan batang terminal | library chart |

Package standar yang tetap dipakai hanya `fmt` (cetak teks), `os` (membaca dan menulis file), `bufio` (membaca input terminal), dan `time` (stopwatch). Keempatnya dipakai untuk input/output dan pengukuran, bukan untuk sorting atau logika algoritma. Package `testing` dipakai hanya pada unit test.

**Metode pengukuran waktu.** Satu kali sort pada input kecil hanya membutuhkan puluhan nanodetik, lebih kecil daripada resolusi timer. Karena itu setiap pengukuran menjalankan sort berulang kali dalam satu batch, lalu total waktunya dibagi jumlah pemanggilan. Pengukuran diulang beberapa kali dan dirata-rata. Urutan iteratif dan rekursif ditukar tiap percobaan untuk mengurangi bias pemanasan dan cache.

**Data sintetis analisis k.** Data dibangkitkan dengan generator acak buatan sendiri pada rentang [0, k-1] dengan seed tetap, sehingga eksperimen bisa diulang. Elemen pertama dan terakhir dipaksa menjadi 0 dan k-1 agar rentang aktual tepat sama dengan k.

**Pengujian kebenaran.** Unit test (`go test ./...`) memeriksa kedua versi pada data campuran, kosong, satu elemen, semua sama, semua negatif, sudah terurut, terbalik, rentang besar, data acak (dibandingkan dengan insertion sort pembanding), dataset asli 2.200 baris, serta input sangat besar (n = 200.000, k = 5.000.000, dan 100.000 nilai identik) untuk memastikan rekursi aman. Test juga memeriksa fungsi buatan sendiri (`atoi`, `parseCSVLine`, `ln`, generator data).

## 5. Hasil Pengujian dan Grafik

### 5.1 Perbandingan pada berbagai ukuran input (data asli atribut N)

Salin dari `output/benchmark_table.md` hasil run di komputer pengujian.

[Tempel tabel dari output/benchmark_table.md di sini]

Spesifikasi komputer pengujian: [prosesor, RAM, sistem operasi, versi Go].

Grafik: sisipkan `output/benchmark_chart.svg` (sumbu x dan y berskala logaritmik).

Catatan: waktu aktual bergantung pada prosesor, sistem operasi, beban komputer, versi Go, dan jumlah pengulangan. Jangan mengisi angka hasil benchmark sebelum menjalankan aplikasi pada komputer pengujian.

**Analisis hasil.** Kolom Iter/(n+k) dan Rek/(n+k) menunjukkan waktu per satuan (n+k). Bila nilainya kira-kira konstan ketika n membesar, waktu tumbuh linear terhadap n+k, sesuai Θ(n+k). [Isi dengan angka kalian: (1) apakah kedua kolom itu relatif konstan, kecuali pada n sangat kecil di mana biaya tetap alokasi memori dan pemanggilan fungsi lebih terasa; (2) berapa kali lipat versi rekursif lebih lambat daripada iteratif (kolom Rasio) dan apakah rasionya relatif stabil; (3) penyebab selisih: versi rekursif melakukan sekitar 2n - 1 pemanggilan fungsi dengan pembuatan stack frame, sedangkan versi iteratif cukup satu loop.]

### 5.2 Skenario data (menu 5)

Salin dari `output/scenario_table.md`.

[Tempel tabel dari output/scenario_table.md di sini]

Skenario yang diuji: data asli, terurut naik, terurut turun, semua nilai sama (k = 1, kasus paling ringan dari sisi k), dan k = 1.000.000 (kasus terberat dari sisi k). Karena Counting Sort tidak membandingkan elemen, urutan awal data (terurut naik, turun, atau acak) tidak mengubah waktu secara berarti. Skenario yang benar-benar memengaruhi waktu adalah besarnya k. [Cocokkan dengan angka kalian.]

## 6. Analisis Pengaruh Rentang k

Atribut N hanya memiliki k = 141, sehingga pengaruh k tidak bisa diamati dari data asli saja. Karena itu dilakukan percobaan dengan data sintetis: jumlah data n dibuat tetap (500 dan 2.200), sedangkan k divariasikan dari 10 sampai 1.000.000. Memori dihitung dari ukuran array (satu `int` = 8 byte): array count = k x 8 byte dan array hasil = n x 8 byte. Kedalaman rekursi adalah batas atas ⌈log2 k⌉ + ⌈log2 f⌉ + 2 (atau ⌈log2 n⌉ + 1 bila lebih besar).

Salin dari `output/range_table.md`:

[Tempel tabel dari output/range_table.md di sini]

Grafik: sisipkan `output/range_time_chart.svg` dan `output/range_memory_chart.svg` (kedua sumbu berskala logaritmik).

### 6.1 Pengaruh terhadap memori

Memori array count tumbuh linear terhadap k dan tidak bergantung pada n: k naik 10 kali lipat, memori count ikut naik 10 kali lipat. Pada k kecil, memori total didominasi array hasil (n x 8 byte). Setelah k melewati n, array count mendominasi. Misalnya pada k = 1.000.000, array count sekitar 7,63 MB, padahal data hanya berisi 500 atau 2.200 elemen, sehingga hampir seluruh sel berisi nol. Pada grafik memori, garis "total" untuk n yang berbeda menyatu dengan garis "array count" di sisi kanan, yang menunjukkan bahwa n tidak lagi berpengaruh.

Versi rekursif membutuhkan tambahan stack, tetapi karena rekursinya divide and conquer, kedalamannya hanya sekitar 13 sampai 23 frame pada seluruh k yang diuji (kolom Depth rekursi). Tambahan memori stack ini sangat kecil dibandingkan array count, sehingga memori kedua versi praktis sama. [Cocokkan dengan kolom Depth rekursi kalian.]

### 6.2 Pengaruh terhadap waktu

Selama k jauh lebih kecil daripada n, suku Θ(n) mendominasi sehingga waktu hampir tidak berubah ketika k dinaikkan. Setelah k mendekati dan melewati n, suku Θ(k) mulai mendominasi dan waktu naik kira-kira sebanding dengan k (pada grafik log-log berupa garis dengan kemiringan mendekati 1). Pada k sangat besar, waktu untuk n = 500 dan n = 2.200 hampir sama karena kerja terbesar adalah mengalokasikan dan menelusuri array count.

Versi rekursif memiliki pola pertumbuhan yang sama dengan iteratif, hanya berada di atasnya dengan faktor konstan (rasio rek/iter). Faktor ini berasal dari jumlah pemanggilan fungsi yang jauh lebih banyak: sekitar 2n - 1 pemanggilan pada tahap hitung dan 2k - 1 pada tahap tulis, jadi pada k besar jumlah pemanggilan rekursif ikut membesar sebanding k. [Cocokkan dengan kolom "Rasio rek/iter" pada tabel kalian dan sebutkan angkanya, termasuk apakah rasio berubah drastis atau relatif stabil di sepanjang k.]

### 6.3 Kapan Counting Sort layak dipakai

Counting Sort efisien bila k = O(n) atau lebih kecil, seperti atribut N (k = 141, n = 2.200). Bila k jauh lebih besar daripada n, algoritma ini boros memori dan waktu, dan algoritma berbasis perbandingan O(n log n) menjadi pilihan yang lebih baik. Batas praktis kira-kira ketika k melebihi n dengan faktor yang cukup besar sehingga suku Θ(k) mengalahkan n log n.

## 7. Kesimpulan

1. Kedua implementasi menghasilkan urutan yang benar dan memiliki kelas kompleksitas waktu Θ(n + k). Untuk versi rekursif, kelas ini diturunkan dari relasi rekurensi T(n) = 2T(n/2) + Θ(1) yang menghasilkan Θ(n) (pohon rekursi dan Teorema Master).
2. Pada data asli atribut N (n = 2.200, k = 141), Counting Sort sangat sesuai karena k jauh lebih kecil daripada n. Hasil benchmark: versi [iteratif/rekursif] lebih cepat, dengan rasio sekitar [angka] kali pada seluruh data. Selisih berasal dari faktor konstan pemanggilan fungsi dan pembuatan stack frame pada versi rekursif, bukan dari perbedaan kelas kompleksitas.
3. Besar rentang k memengaruhi memori secara linear (k x 8 byte untuk array count) dan memengaruhi waktu setelah k mendekati atau melampaui n. Pada k = 1.000.000, array count sekitar 7,63 MB untuk data yang hanya berisi ratusan hingga ribuan elemen.
4. Pola rekursi menentukan efisiensi memori. Rekursi divide and conquer menjaga kedalaman stack tetap O(log n + log k), sehingga aman untuk ukuran besar, sedangkan rekursi linear akan memiliki kedalaman n + k. Namun versi iteratif tetap lebih cepat secara konstan karena tidak ada overhead pemanggilan fungsi.
5. Urutan awal data tidak memengaruhi waktu Counting Sort. Yang berpengaruh adalah n dan k.
6. Counting Sort layak dipakai bila k relatif kecil dibandingkan n atau sebanding dengan n.

## 8. Referensi

1. Crop Recommendation Dataset, Kaggle: https://www.kaggle.com/datasets/atharvaingle/crop-recommendation-dataset
2. Dokumen Deskripsi Tugas Besar Analisis Kompleksitas Algoritma, Semester Ganjil 2026/2027.
3. Dokumentasi Go: https://go.dev/doc/
4. Cormen, T. H., Leiserson, C. E., Rivest, R. L., Stein, C. Introduction to Algorithms (bab Sorting in Linear Time dan bab Divide-and-Conquer: Master Theorem).
