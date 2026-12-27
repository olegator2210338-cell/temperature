// Package console відповідає лише за подання результату аналізу в текстовому
// вигляді. Він пише в переданий io.Writer, не читає аргументи й не завершує процес.
package console

import (
	"bufio"
	"fmt"
	"io"
	"sort"

	"github.com/olegator2210338-cell/temperature/console/analyzer"
)

const (
	colorBlue = "\033[34m"
	colorRed  = "\033[31m"
	colorOff  = "\033[0m"
)

// paint фарбує текст за категорією значення, якщо кольори ввімкнено:
// мороз — синім, спекотно — червоним.
func paint(color bool, v float64, text string) string {
	if !color {
		return text
	}
	switch analyzer.Categorize(v) {
	case analyzer.Frost:
		return colorBlue + text + colorOff
	case analyzer.Hot:
		return colorRed + text + colorOff
	}
	return text
}

// Render записує повний звіт у w. Якщо color == false, керівних
// ANSI-послідовностей у виводі немає. Округлення застосовується лише тут.
func Render(w io.Writer, r analyzer.Report, color bool) error {
	bw := bufio.NewWriter(w)
	u := analyzer.Unit

	fmt.Fprintf(bw, "Середня температура доби, %s, місто %s (%d діб):\n", u, r.City, len(r.Values))
	for i, v := range r.Values {
		fmt.Fprintf(bw, "  доба %3d: %s\n", i+1, paint(color, v, fmt.Sprintf("%6.1f %s", v, u)))
	}

	st := r.Stats
	fmt.Fprintln(bw, "\nПідсумки:")
	fmt.Fprintf(bw, "  Кількість діб:  %d\n", st.Count)
	fmt.Fprintf(bw, "  Сума температур: %.1f %s\n", st.Sum, u)
	fmt.Fprintf(bw, "  Найхолодніше:   %s\n", paint(color, st.Min, fmt.Sprintf("%.1f %s", st.Min, u)))
	fmt.Fprintf(bw, "  Найтепліше:     %s\n", paint(color, st.Max, fmt.Sprintf("%.1f %s", st.Max, u)))
	fmt.Fprintf(bw, "  Середнє:        %.2f %s\n", st.Avg, u)

	fmt.Fprintln(bw, "\nКатегорії:")
	fmt.Fprintf(bw, "  %-12s | %-10s | %s\n", "Категорія", "Діапазон", "Кількість")
	fmt.Fprintln(bw, "  -------------+------------+----------")
	for _, c := range r.Categories {
		fmt.Fprintf(bw, "  %-12s | %-10s | %d\n", c.Category, c.Category.Range(), c.Count)
	}

	fmt.Fprintln(bw, "\nПовторювані значення:")
	if len(r.Repeats) == 0 {
		fmt.Fprintln(bw, "  повторів немає")
	} else {
		reps := append([]analyzer.Repeat(nil), r.Repeats...)
		sort.Slice(reps, func(i, j int) bool { return reps[i].Value < reps[j].Value })
		for _, rep := range reps {
			fmt.Fprintf(bw, "  %.1f %s — %d раз(и)\n", rep.Value, u, rep.Count)
		}
	}
	return bw.Flush()
}
