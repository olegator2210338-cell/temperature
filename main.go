package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/temperature"
)

const (
	minAllowed = -30.0
	maxAllowed = 45.0
	unit       = "°C"

	colorBlue = "\033[34m"
	colorRed  = "\033[31m"
	colorOff  = "\033[0m"
)

func main() {
	// Читання кількості діб.
	// Scanf("%c") читає по одному символу до кінця рядка.
	var count int
	for {
		fmt.Print("Кількість діб count (5..100): ")
		line := ""
		var ch rune
		for ch != '\n' {
			if _, err := fmt.Scanf("%c", &ch); err != nil {
				fmt.Println("\nПомилка читання:", err)
				return
			}
			line += string(ch)
		}
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil || n < 5 || n > 100 {
			fmt.Println("Помилка: введіть ціле число від 5 до 100.")
			continue
		}
		count = n
		break
	}

	// Читання міста (назва може складатися з кількох слів)
	var city string
	for city == "" {
		fmt.Print("Місто city (наприклад, Вінниця): ")
		line := ""
		var ch rune
		for ch != '\n' {
			if _, err := fmt.Scanf("%c", &ch); err != nil {
				fmt.Println("\nПомилка читання:", err)
				return
			}
			line += string(ch)
		}
		city = strings.TrimSpace(line)
		if city == "" {
			fmt.Println("Помилка: порожній рядок заборонено.")
		}
	}

	lowrange := 0
	uprange := 0
	fmt.Print("Введіть межу (Наприклад -25; 5): ")
	fmt.Scanf("%d; %d", &lowrange, &uprange)
	if lowrange >= uprange {
		fmt.Println("Помилка: нижня межа повинна бути меншою за верхню.")
		return
	}

	values, err := temperature.Generate(count, city)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}
	if len(values) == 0 {
		fmt.Println("Генератор повернув порожній зріз.")
		return
	}

	// Перевірка діапазону
	for i, v := range values {
		if math.IsNaN(v) || v < minAllowed || v > maxAllowed {
			fmt.Printf("Помилка даних: значення #%d = %.1f поза діапазоном [%.1f; %.1f]\n",
				i+1, v, minAllowed, maxAllowed)
			return
		}
	}

	for d := range values {
		if d < lowrange || d > uprange {
			fmt.Printf("Помилка: значення %.1f поза межами [%d; %d]\n", d, lowrange, uprange)
			return
		}
	}

	// Вивід значень, підрахунок суми, мінімуму, максимуму та категорій.
	// Категорії: 0 - мороз, 1 - прохолодно, 2 - комфортно, 3 - спекотно.
	var counts [4]int
	sum := 0.0
	minT, maxT := values[0], values[0]

	fmt.Printf("\nСередня температура доби, %s, місто %s (%d діб):\n", unit, city, len(values))
	for i, v := range values {
		sum += v
		if v < minT {
			minT = v
		}
		if v > maxT {
			maxT = v
		}

		color, off := "", ""
		switch {
		case v < 0:
			counts[0]++
			color, off = colorBlue, colorOff
		case v < 15:
			counts[1]++
		case v <= 25:
			counts[2]++
		default:
			counts[3]++
			color, off = colorRed, colorOff
		}
		fmt.Printf("  доба %3d: %s%6.1f %s%s\n", i+1, color, v, unit, off)
	}
	avg := sum / float64(len(values))

	// Колір для найнижчої та найвищої температури
	minColor, minOff := "", ""
	if minT < 0 {
		minColor, minOff = colorBlue, colorOff
	} else if minT > 25 {
		minColor, minOff = colorRed, colorOff
	}
	maxColor, maxOff := "", ""
	if maxT < 0 {
		maxColor, maxOff = colorBlue, colorOff
	} else if maxT > 25 {
		maxColor, maxOff = colorRed, colorOff
	}

	fmt.Println("\nПідсумки:")
	fmt.Printf("  Кількість діб:  %d\n", len(values))
	fmt.Printf("  Сума температур (проміжний результат): %.1f %s\n", sum, unit)
	fmt.Printf("  Найхолодніше:   %s%.1f %s%s\n", minColor, minT, unit, minOff)
	fmt.Printf("  Найтепліше:     %s%.1f %s%s\n", maxColor, maxT, unit, maxOff)
	fmt.Printf("  Середнє:        %.2f %s\n", avg, unit)

	// Таблиця категорій
	names := [4]string{"мороз", "прохолодно", "комфортно", "спекотно"}
	ranges := [4]string{"нижче 0", "0 – 14,9", "15 – 25", "понад 25"}
	fmt.Println("\nКатегорії:")
	fmt.Printf("  %-12s | %-10s | %s\n", "Категорія", "Діапазон", "Кількість")
	fmt.Println("  -------------+------------+----------")
	for c := 0; c < 4; c++ {
		fmt.Printf("  %-12s | %-10s | %d\n", names[c], ranges[c], counts[c])
	}

	// Повтори вкладеними циклами
	rn := make(map[float64]int)
	for i := 0; i < len(values); i++ {
		cnt := 0
		for j := 0; j < len(values); j++ {
			if values[j] == values[i] {
				cnt++
			}
		}
		if cnt > 1 {
			rn[values[i]] = cnt
		}
	}

	// Повтори через map
	all := make(map[float64]int)
	for _, v := range values {
		all[v]++
	}
	rm := make(map[float64]int)
	for v, c := range all {
		if c > 1 {
			rm[v] = c
		}
	}

	fmt.Println("\nПовторювані значення:")
	if len(rn) == 0 {
		fmt.Println("  повторів немає")
	} else {
		keys := make([]float64, 0, len(rn))
		for k := range rn {
			keys = append(keys, k)
		}
		sort.Float64s(keys)
		for _, k := range keys {
			fmt.Printf("  %.1f %s — %d раз(и)\n", k, unit, rn[k])
		}
	}

	// Порівняння результатів двох методів
	equal := len(rn) == len(rm)
	for k, v := range rn {
		if rm[k] != v {
			equal = false
		}
	}
	fmt.Println("Обидва методи підрахунку повторів дають однаковий результат:", equal)
}
