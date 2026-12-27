package analyzer

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

// Статичний набір з ручним розрахунком:
// {10, -5, 30, 25, 15, 10}
// сума = 10-5+30+25+15+10 = 85, середнє = 85/6 ≈ 14,1667, min = -5, max = 30.
// Категорії: -5 → мороз(1); 10, 10 → прохолодно(2); 25, 15 → комфортно(2); 30 → спекотно(1).
// Повтори: 10 зустрічається двічі.
var manual = []float64{10, -5, 30, 25, 15, 10}

func TestStatsManual(t *testing.T) {
	s, err := NewTemperatureSeries("Вінниця", manual)
	if err != nil {
		t.Fatal(err)
	}
	got := s.Stats()
	want := Stats{Count: 6, Sum: 85, Min: -5, Max: 30, Avg: 85.0 / 6.0}
	if got.Count != want.Count || got.Sum != want.Sum || got.Min != want.Min || got.Max != want.Max {
		t.Errorf("Stats() = %+v, очікували %+v", got, want)
	}
	if math.Abs(got.Avg-want.Avg) > 1e-9 {
		t.Errorf("Avg = %v, очікували %v", got.Avg, want.Avg)
	}
}

func TestCategorizeBoundaries(t *testing.T) {
	tests := []struct {
		v    float64
		want Category
	}{
		{-30, Frost}, {-0.1, Frost}, {0, Cool}, {14.9, Cool},
		{15, Comfortable}, {25, Comfortable}, {25.1, Hot}, {45, Hot},
	}
	for _, tc := range tests {
		t.Run(tc.want.String(), func(t *testing.T) {
			if got := Categorize(tc.v); got != tc.want {
				t.Errorf("Categorize(%v) = %v, очікували %v", tc.v, got, tc.want)
			}
		})
	}
}

func TestCategoryCounts(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   []int // у порядку Frost, Cool, Comfortable, Hot
	}{
		{"ручний набір", manual, []int{1, 2, 2, 1}},
		{"межі категорій", []float64{-0.1, 0, 14.9, 15, 25, 25.1}, []int{1, 2, 2, 1}},
		{"усе спекотно", []float64{30, 31, 32, 33, 34}, []int{0, 0, 0, 5}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewTemperatureSeries("Вінниця", tc.values)
			if err != nil {
				t.Fatal(err)
			}
			got := s.CategoryCounts()
			if len(got) != 4 {
				t.Fatalf("очікували 4 категорії, отримали %d", len(got))
			}
			for i, c := range got {
				if c.Category != categories[i] {
					t.Errorf("порядок: позиція %d = %v, очікували %v", i, c.Category, categories[i])
				}
			}
			for i, c := range got {
				if c.Count != tc.want[i] {
					t.Errorf("%v: %d, очікували %d", c.Category, c.Count, tc.want[i])
				}
			}
		})
	}
}

func TestRepeats(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   []Repeat
	}{
		{"без повторів", []float64{1, 2, 3, 4, 5}, []Repeat{}},
		{"один повтор", manual, []Repeat{{10, 2}}},
		{"кілька повторів у порядку зростання",
			[]float64{20, 5, 20, -3, 5, 20}, []Repeat{{5, 2}, {20, 3}}},
		{"повтор нуля і від'ємного", []float64{0, 0, -2.5, -2.5, 7}, []Repeat{{-2.5, 2}, {0, 2}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewTemperatureSeries("Вінниця", tc.values)
			if err != nil {
				t.Fatal(err)
			}
			got := s.Repeats()
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Repeats() = %v, очікували %v", got, tc.want)
			}
		})
	}
}

func TestNewTemperatureSeriesErrors(t *testing.T) {
	ok := []float64{1, 2, 3, 4, 5}
	tests := []struct {
		name   string
		city   string
		values []float64
		want   error
	}{
		{"порожній набір", "Вінниця", nil, ErrCount},
		{"недостатній набір", "Вінниця", []float64{1, 2, 3, 4}, ErrCount},
		{"завеликий набір", "Вінниця", make([]float64, MaxCount+1), ErrCount},
		{"нижче діапазону", "Вінниця", []float64{1, 2, 3, 4, -30.1}, ErrRange},
		{"вище діапазону", "Вінниця", []float64{1, 2, 3, 4, 45.1}, ErrRange},
		{"NaN", "Вінниця", []float64{1, 2, 3, 4, math.NaN()}, ErrRange},
		{"порожнє місто", "   ", ok, ErrSubject},
		{"задовга назва", strings.Repeat("я", MaxSubjectLen+1), ok, ErrSubject},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewTemperatureSeries(tc.city, tc.values)
			if !errors.Is(err, tc.want) {
				t.Errorf("помилка = %v, очікували %v", err, tc.want)
			}
		})
	}
}

func TestNewTemperatureSeriesBoundsAccepted(t *testing.T) {
	// межові допустимі значення діапазону й межові довжини
	if _, err := NewTemperatureSeries("Вінниця", []float64{-30, 45, -30, 45, 0}); err != nil {
		t.Errorf("межі діапазону мають бути допустимі: %v", err)
	}
	if _, err := NewTemperatureSeries("Вінниця", make([]float64, MaxCount)); err != nil {
		t.Errorf("MaxCount значень має бути допустимо: %v", err)
	}
	if _, err := NewTemperatureSeries(strings.Repeat("я", MaxSubjectLen), manual); err != nil {
		t.Errorf("назва довжиною MaxSubjectLen має бути допустима: %v", err)
	}
}

func TestSeriesIsIsolatedFromCaller(t *testing.T) {
	in := []float64{1, 2, 3, 4, 5}
	s, err := NewTemperatureSeries("  Вінниця ", in)
	if err != nil {
		t.Fatal(err)
	}
	in[0] = 99
	s.Values()[1] = 99
	if got := s.Values(); got[0] != 1 || got[1] != 2 {
		t.Errorf("ряд змінився ззовні: %v", got)
	}
	if s.City() != "Вінниця" {
		t.Errorf("City() = %q, очікували очищену назву", s.City())
	}
}

func TestAnalyze(t *testing.T) {
	s, err := NewTemperatureSeries("Вінниця", manual)
	if err != nil {
		t.Fatal(err)
	}
	r := s.Analyze()
	if r.City != "Вінниця" || r.Stats.Count != 6 || len(r.Categories) != 4 ||
		!reflect.DeepEqual(r.Repeats, []Repeat{{10, 2}}) {
		t.Errorf("неправильний звіт: %+v", r)
	}
}

func TestValidateCount(t *testing.T) {
	for _, n := range []int{-1, 0, 4, 101} {
		if !errors.Is(ValidateCount(n), ErrCount) {
			t.Errorf("ValidateCount(%d) мав повернути ErrCount", n)
		}
	}
	for _, n := range []int{5, 20, 100} {
		if err := ValidateCount(n); err != nil {
			t.Errorf("ValidateCount(%d) = %v, очікували nil", n, err)
		}
	}
}
