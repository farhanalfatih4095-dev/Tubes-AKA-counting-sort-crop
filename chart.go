package main

import "fmt"

func repeatChar(c byte, n int) string {
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = c
	}
	return string(buf)
}

// printBarChart menampilkan grafik batang horizontal di terminal (skala logaritmik).
// '#' = iteratif, '=' = rekursif. Panjang batang proporsional terhadap ln(waktu).
func printBarChart(title string, labels []string, iter, rec []int64) {
	const width = 44
	lo, hi := int64(0), int64(0)
	first := true
	for i := range labels {
		for _, v := range [2]int64{iter[i], rec[i]} {
			if v < 1 {
				v = 1
			}
			if first {
				lo, hi = v, v
				first = false
				continue
			}
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	barLen := func(v int64) int {
		if v < 1 {
			v = 1
		}
		if hi == lo {
			return width
		}
		f := (ln(float64(v)) - ln(float64(lo))) / (ln(float64(hi)) - ln(float64(lo)))
		return 1 + int(f*float64(width-1)+0.5)
	}
	fmt.Println(title)
	fmt.Println("  (skala log)   # = Iteratif    = = Rekursif")
	for i, label := range labels {
		fmt.Printf("%-30s I |%s %d ns\n", label, repeatChar('#', barLen(iter[i])), iter[i])
		fmt.Printf("%-30s R |%s %d ns\n", "", repeatChar('=', barLen(rec[i])), rec[i])
	}
}

// chartSeries adalah satu garis pada grafik.
type chartSeries struct {
	Name  string
	Color string
	Dash  string // contoh "6 4" untuk garis putus-putus, kosong untuk garis penuh
	Ys    []float64
}

func xmlEscape(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			out = append(out, "&amp;"...)
		case '<':
			out = append(out, "&lt;"...)
		case '>':
			out = append(out, "&gt;"...)
		default:
			out = append(out, s[i])
		}
	}
	return string(out)
}

// writeLineChartSVG membuat grafik garis SVG tanpa dependensi eksternal.
// logX/logY mengaktifkan skala logaritmik pada sumbu terkait. Skala log penting
// ketika data menyebar jauh (misalnya k dari 10 sampai 1.000.000), karena kalau
// linear titik-titik kecil akan menumpuk di pojok kiri bawah.
func writeLineChartSVG(path, title, xLabel, yLabel string, xs []float64, series []chartSeries, logX, logY bool) error {
	if len(xs) == 0 || len(series) == 0 {
		return fmt.Errorf("tidak ada data grafik")
	}
	const width, height = 900.0, 560.0
	const left, right, top, bottom = 90.0, 40.0, 70.0, 95.0
	plotW, plotH := width-left-right, height-top-bottom

	// Rentang sumbu X.
	xMin, xMax := xs[0], xs[0]
	for _, x := range xs {
		if x < xMin {
			xMin = x
		}
		if x > xMax {
			xMax = x
		}
	}
	if logX && xMin < 1 {
		xMin = 1
	}

	// Rentang sumbu Y.
	yMin, yMax := 0.0, 0.0
	first := true
	for _, s := range series {
		for _, y := range s.Ys {
			if logY && y < 1 {
				y = 1
			}
			if first {
				yMin, yMax = y, y
				first = false
				continue
			}
			if y < yMin {
				yMin = y
			}
			if y > yMax {
				yMax = y
			}
		}
	}
	var yLo, yHi float64
	if logY {
		yLo = 1.0
		for yLo*10 <= yMin {
			yLo *= 10
		}
		yHi = yLo
		for yHi < yMax {
			yHi *= 10
		}
		if yHi == yLo {
			yHi = yLo * 10
		}
	} else {
		yLo = 0
		yHi = yMax * 1.1
		if yHi <= 0 {
			yHi = 1
		}
	}

	posX := func(v float64) float64 {
		var f float64
		switch {
		case xMax == xMin:
			f = 0.5
		case logX:
			f = (ln(v) - ln(xMin)) / (ln(xMax) - ln(xMin))
		default:
			f = (v - xMin) / (xMax - xMin)
		}
		return left + plotW*f
	}
	posY := func(v float64) float64 {
		var f float64
		if logY {
			if v < 1 {
				v = 1
			}
			f = (ln(v) - ln(yLo)) / (ln(yHi) - ln(yLo))
		} else {
			f = (v - yLo) / (yHi - yLo)
		}
		return top + plotH*(1-f)
	}

	var b textBuilder
	b.Printf(`<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`, width, height, width, height)
	b.Printf(`<rect width="100%%" height="100%%" fill="white"/>`)
	b.Printf(`<text x="%.1f" y="32" text-anchor="middle" font-size="19" font-family="Arial" font-weight="bold">%s</text>`, width/2, xmlEscape(title))

	// Garis bantu horizontal + label sumbu Y.
	if logY {
		for v := yLo; v <= yHi*1.0001; v *= 10 {
			y := posY(v)
			b.Printf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#dddddd"/>`, left, y, left+plotW, y)
			b.Printf(`<text x="%.1f" y="%.1f" text-anchor="end" font-size="12" font-family="Arial">%s</text>`, left-8, y+4, compact(v))
		}
	} else {
		for i := 0; i <= 5; i++ {
			val := yHi * float64(i) / 5
			y := posY(val)
			b.Printf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#dddddd"/>`, left, y, left+plotW, y)
			b.Printf(`<text x="%.1f" y="%.1f" text-anchor="end" font-size="12" font-family="Arial">%s</text>`, left-8, y+4, compact(val))
		}
	}

	// Garis bantu vertikal + label sumbu X (satu per titik data).
	for _, x := range xs {
		px := posX(x)
		b.Printf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#eeeeee"/>`, px, top, px, top+plotH)
		b.Printf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="11" font-family="Arial">%s</text>`, px, top+plotH+20, compact(x))
	}

	// Sumbu.
	b.Printf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="black"/>`, left, top, left, top+plotH)
	b.Printf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="black"/>`, left, top+plotH, left+plotW, top+plotH)

	// Garis data + titik.
	for _, s := range series {
		pts := make([]string, 0, len(xs))
		for i, x := range xs {
			if i >= len(s.Ys) {
				break
			}
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", posX(x), posY(s.Ys[i])))
		}
		dash := ""
		if s.Dash != "" {
			dash = fmt.Sprintf(` stroke-dasharray="%s"`, s.Dash)
		}
		b.Printf(`<polyline fill="none" stroke="%s" stroke-width="2.5"%s points="%s"/>`, s.Color, dash, joinStrings(pts, " "))
		for i, x := range xs {
			if i >= len(s.Ys) {
				break
			}
			b.Printf(`<circle cx="%.1f" cy="%.1f" r="3.5" fill="%s"/>`, posX(x), posY(s.Ys[i]), s.Color)
		}
	}

	// Judul sumbu.
	b.Printf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="14" font-family="Arial">%s</text>`, left+plotW/2, height-28, xmlEscape(xLabel))
	b.Printf(`<text x="22" y="%.1f" transform="rotate(-90 22 %.1f)" text-anchor="middle" font-size="14" font-family="Arial">%s</text>`, top+plotH/2, top+plotH/2, xmlEscape(yLabel))

	// Legenda (kiri atas area plot).
	legendH := 12.0 + 20.0*float64(len(series))
	b.Printf(`<rect x="%.1f" y="%.1f" width="250" height="%.1f" fill="white" fill-opacity="0.85" stroke="#cccccc"/>`, left+10, top+8, legendH)
	for i, s := range series {
		ly := top + 26 + 20*float64(i)
		dash := ""
		if s.Dash != "" {
			dash = fmt.Sprintf(` stroke-dasharray="%s"`, s.Dash)
		}
		b.Printf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2.5"%s/>`, left+18, ly, left+48, ly, s.Color, dash)
		b.Printf(`<text x="%.1f" y="%.1f" font-size="12" font-family="Arial">%s</text>`, left+56, ly+4, xmlEscape(s.Name))
	}

	b.WriteString(`</svg>`)
	return writeFile(path, b.Bytes())
}
