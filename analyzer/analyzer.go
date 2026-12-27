// Package analyzer містить предметну логіку аналізу середніх добових
// температур повітря: перевірку вхідних даних, статистику, категорії та повтори.
// Пакет не читає аргументи, не друкує результат і не завершує процес.
package analyzer

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// Предметні межі варіанта «температура повітря».
const (
	Unit          = "°C"
	MinValue      = -30.0 // найнижча допустима температура
	MaxValue      = 45.0  // найвища допустима температура
	MinCount      = 5     // мінімальна кількість діб
	MaxCount      = 100   // максимальна кількість діб
	MaxSubjectLen = 100   // максимальна довжина назви міста (у символах)
)

// Помилки пакета. Перевіряйте їх через errors.Is.
var (
	ErrCount   = errors.New("некоректна кількість значень")
	ErrSubject = errors.New("некоректна назва міста")
	ErrRange   = errors.New("значення поза допустимим діапазоном")
	ErrIndex   = errors.New("некоректний індекс вимірювання")
)

// Category — категорія температури. Порядок констант визначає порядок
// виведення категорій у результаті.
type Category int

const (
	Frost       Category = iota // мороз: нижче 0
	Cool                        // прохолодно: від 0 до 15 (не включно)
	Comfortable                 // комфортно: від 15 до 25 включно
	Hot                         // спекотно: понад 25
)

// categories — незмінний порядок категорій у зовнішньому результаті.
var categories = [...]Category{Frost, Cool, Comfortable, Hot}

// String повертає назву категорії.
func (c Category) String() string {
	switch c {
	case Frost:
		return "мороз"
	case Cool:
		return "прохолодно"
	case Comfortable:
		return "комфортно"
	case Hot:
		return "спекотно"
	}
	return "невідомо"
}

// Range повертає текстовий опис діапазону категорії.
func (c Category) Range() string {
	switch c {
	case Frost:
		return "нижче 0"
	case Cool:
		return "0 – 14,9"
	case Comfortable:
		return "15 – 25"
	case Hot:
		return "понад 25"
	}
	return ""
}

// Categorize визначає категорію температури. Межі: 0 і 15 належать верхній
// категорії, 25 ще комфортно, понад 25 — спекотно.
func Categorize(t float64) Category {
	switch {
	case t < 0:
		return Frost
	case t < 15:
		return Cool
	case t <= 25:
		return Comfortable
	default:
		return Hot
	}
}

// ValidateCount перевіряє кількість значень (MinCount..MaxCount включно).
func ValidateCount(n int) error {
	if n < MinCount || n > MaxCount {
		return fmt.Errorf("%w: %d (дозволено від %d до %d)", ErrCount, n, MinCount, MaxCount)
	}
	return nil
}

// NormalizeSubject очищає назву міста від зайвих пробілів і перевіряє її.
func NormalizeSubject(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("%w: порожнє значення", ErrSubject)
	}
	if n := utf8.RuneCountInString(s); n > MaxSubjectLen {
		return "", fmt.Errorf("%w: %d символів (максимум %d)", ErrSubject, n, MaxSubjectLen)
	}
	return s, nil
}

// TemperatureSeries — ряд середніх добових температур одного міста.
// Значення створюється лише через NewTemperatureSeries і після цього не
// змінюється: поля неекспортовані, а Values повертає копію зрізу.
type TemperatureSeries struct {
	city   string
	values []float64
}

// NewTemperatureSeries створює ряд, перевіряючи інваріанти: назва міста
// непорожня й не задовга, кількість значень у межах MinCount..MaxCount,
// кожне значення є числом у межах MinValue..MaxValue. Вхідний зріз копіюється.
func NewTemperatureSeries(city string, values []float64) (TemperatureSeries, error) {
	city, err := NormalizeSubject(city)
	if err != nil {
		return TemperatureSeries{}, err
	}
	if err := ValidateCount(len(values)); err != nil {
		return TemperatureSeries{}, err
	}
	for i, v := range values {
		if math.IsNaN(v) || v < MinValue || v > MaxValue {
			return TemperatureSeries{}, fmt.Errorf("%w: значення #%d = %.1f, дозволено [%.1f; %.1f]",
				ErrRange, i+1, v, MinValue, MaxValue)
		}
	}
	return TemperatureSeries{city: city, values: append([]float64(nil), values...)}, nil
}

// City повертає назву міста.
func (s TemperatureSeries) City() string { return s.city }

// Len повертає кількість значень.
func (s TemperatureSeries) Len() int { return len(s.values) }

// Values повертає копію значень, тому зовнішній код не може змінити ряд.
func (s TemperatureSeries) Values() []float64 {
	return append([]float64(nil), s.values...)
}

// WithTemperature повертає новий незалежний ряд, у якому значення з індексом
// index (від 0) замінено на value. Початковий ряд не змінюється.
func (s TemperatureSeries) WithTemperature(index int, value float64) (TemperatureSeries, error) {
	if index < 0 || index >= len(s.values) {
		return TemperatureSeries{}, fmt.Errorf("%w: %d (кількість значень: %d)",
			ErrIndex, index, len(s.values))
	}
	values := s.Values()
	values[index] = value
	return NewTemperatureSeries(s.city, values)
}

// Stats — підсумкові показники ряду.
type Stats struct {
	Count         int
	Sum, Min, Max float64
	Avg           float64
}

// CategoryCount — кількість значень в одній категорії.
type CategoryCount struct {
	Category Category
	Count    int
}

// Repeat — значення, що зустрілося більше одного разу.
type Repeat struct {
	Value float64
	Count int
}

// Report — повний результат аналізу.
type Report struct {
	City       string
	Values     []float64
	Stats      Stats
	Categories []CategoryCount // завжди 4 елементи в порядку Frost..Hot
	Repeats    []Repeat        // за зростанням значення
}

// Stats обчислює кількість, суму, мінімум, максимум і середнє.
// Округлення не застосовується: воно потрібне лише для відображення.
func (s TemperatureSeries) Stats() Stats {
	if len(s.values) == 0 {
		return Stats{}
	}
	st := Stats{Count: len(s.values), Min: s.values[0], Max: s.values[0]}
	for _, v := range s.values {
		st.Sum += v
		if v < st.Min {
			st.Min = v
		}
		if v > st.Max {
			st.Max = v
		}
	}
	st.Avg = st.Sum / float64(st.Count)
	return st
}

// CategoryCounts рахує значення за категоріями у незмінному порядку.
func (s TemperatureSeries) CategoryCounts() []CategoryCount {
	var counts [len(categories)]int
	for _, v := range s.values {
		counts[Categorize(v)]++
	}
	res := make([]CategoryCount, 0, len(categories))
	for _, c := range categories {
		res = append(res, CategoryCount{Category: c, Count: counts[c]})
	}
	return res
}

// Repeats знаходить значення, що повторюються, та їх частоти.
// Порівняння точне, результат відсортовано за зростанням значення.
func (s TemperatureSeries) Repeats() []Repeat {
	freq := make(map[float64]int, len(s.values))
	for _, v := range s.values {
		freq[v]++
	}
	res := make([]Repeat, 0)
	for v, c := range freq {
		if c > 1 {
			res = append(res, Repeat{Value: v, Count: c})
		}
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Value < res[j].Value })
	return res
}

// Analyze виконує повний аналіз ряду.
func (s TemperatureSeries) Analyze() Report {
	return Report{
		City:       s.city,
		Values:     s.Values(),
		Stats:      s.Stats(),
		Categories: s.CategoryCounts(),
		Repeats:    s.Repeats(),
	}
}
