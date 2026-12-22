package main

import (
	"fmt"
	"os"
)

// loadIntegerColumn membaca satu kolom bertipe integer dari file CSV.
// Parser CSV (splitLines, parseCSVLine) dan konversi angka (atoi) dibuat sendiri
// di util.go, tanpa encoding/csv, strconv, maupun strings.
func loadIntegerColumn(path, column string) ([]int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := string(raw)
	// Buang BOM UTF-8 kalau ada (file CSV dari Excel kadang menyertakannya).
	if len(text) >= 3 && text[0] == 0xEF && text[1] == 0xBB && text[2] == 0xBF {
		text = text[3:]
	}

	lines := splitLines(text)
	if len(lines) < 2 {
		return nil, fmt.Errorf("dataset kosong")
	}

	columnIndex := -1
	for i, name := range parseCSVLine(lines[0]) {
		if trimSpace(name) == column {
			columnIndex = i
			break
		}
	}
	if columnIndex < 0 {
		return nil, fmt.Errorf("kolom %q tidak ditemukan", column)
	}

	values := make([]int, 0, len(lines)-1)
	for i, line := range lines[1:] {
		if trimSpace(line) == "" {
			continue
		}
		rowNumber := i + 2 // +1 untuk header, +1 karena nomor baris dimulai dari 1
		row := parseCSVLine(line)
		if columnIndex >= len(row) {
			return nil, fmt.Errorf("baris %d tidak lengkap", rowNumber)
		}
		v, ok := atoi(row[columnIndex])
		if !ok {
			return nil, fmt.Errorf("nilai %q pada baris %d bukan integer", row[columnIndex], rowNumber)
		}
		values = append(values, v)
	}
	return values, nil
}
