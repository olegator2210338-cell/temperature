package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// fakeSource — тестова реалізація джерела даних зі статичними значеннями.
type fakeSource struct {
	values  []float64
	err     error
	seedArg *int64 // запам'ятовує seed, з яким викликали генератор
}

func (f *fakeSource) Generate(count int, city string) ([]float64, error) {
	return f.values, f.err
}

func (f *fakeSource) GenerateWithSeed(count int, city string, seed int64) ([]float64, error) {
	f.seedArg = &seed
	return f.values, f.err
}

func exec(src source, args ...string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = run(args, &out, &errb, src)
	return code, out.String(), errb.String()
}

func good() *fakeSource {
	return &fakeSource{values: []float64{10, -5, 30, 25, 15, 10}}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		src        *fakeSource
		wantCode   int
		wantStdout string // підрядок у stdout
		wantStderr string // підрядок у stderr
	}{
		{"успіх", []string{"analyze", "--count", "6", "--subject", "Вінниця"}, good(), 0, "місто Вінниця", ""},
		{"успіх після --", []string{"--", "analyze", "--count", "6", "--subject", "Вінниця"}, good(), 0, "Кількість діб:  6", ""},
		{"місто з кількох слів", []string{"analyze", "--count", "6", "--subject", "Кривий Ріг"}, good(), 0, "місто Кривий Ріг", ""},
		{"місто, що починається з -", []string{"analyze", "--count", "6", "--subject=-Тест"}, good(), 0, "місто -Тест", ""},
		{"count=5", []string{"analyze", "--count", "5", "--subject", "А"}, good(), 0, "", ""},
		{"count=100", []string{"analyze", "--count", "100", "--subject", "А"}, good(), 0, "", ""},
		{"без аргументів", nil, good(), 2, "", "Використання"},
		{"help", []string{"help"}, good(), 0, "Використання", ""},
		{"version", []string{"version"}, good(), 0, version, ""},
		{"analyze -h", []string{"analyze", "-h"}, good(), 0, "--count", ""},
		{"невідома підкоманда", []string{"foo"}, good(), 2, "", "невідома підкоманда"},
		{"невідомий прапорець", []string{"analyze", "--count", "6", "--subject", "А", "--x", "1"}, good(), 2, "", "помилка"},
		{"немає count", []string{"analyze", "--subject", "А"}, good(), 2, "", "--count"},
		{"немає subject", []string{"analyze", "--count", "6"}, good(), 2, "", "--subject"},
		{"count=4", []string{"analyze", "--count", "4", "--subject", "А"}, good(), 2, "", "кількість"},
		{"count=101", []string{"analyze", "--count", "101", "--subject", "А"}, good(), 2, "", "кількість"},
		{"count=0", []string{"analyze", "--count", "0", "--subject", "А"}, good(), 2, "", "кількість"},
		{"count від'ємний", []string{"analyze", "--count", "-5", "--subject", "А"}, good(), 2, "", "кількість"},
		{"count нечисловий", []string{"analyze", "--count", "abc", "--subject", "А"}, good(), 2, "", "помилка"},
		{"порожній subject", []string{"analyze", "--count", "6", "--subject", "   "}, good(), 2, "", "назва міста"},
		{"задовгий subject", []string{"analyze", "--count", "6", "--subject", strings.Repeat("я", 101)}, good(), 2, "", "назва міста"},
		{"зайвий аргумент", []string{"analyze", "--count", "6", "--subject", "А", "зайве"}, good(), 2, "", "зайві аргументи"},
		{"помилка генератора", []string{"analyze", "--count", "6", "--subject", "А"},
			&fakeSource{err: errors.New("збій")}, 1, "", "помилка генератора"},
		{"дані поза діапазоном", []string{"analyze", "--count", "6", "--subject", "А"},
			&fakeSource{values: []float64{1, 2, 3, 4, 5, 99}}, 1, "", "помилка даних"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := exec(tc.src, tc.args...)
			if code != tc.wantCode {
				t.Errorf("код = %d, очікували %d\nstdout: %s\nstderr: %s", code, tc.wantCode, stdout, stderr)
			}
			if !strings.Contains(stdout, tc.wantStdout) {
				t.Errorf("у stdout немає %q:\n%s", tc.wantStdout, stdout)
			}
			if !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("у stderr немає %q:\n%s", tc.wantStderr, stderr)
			}
			if tc.wantCode != 0 && stdout != "" && tc.name != "без аргументів" {
				t.Errorf("при помилці stdout має бути порожнім:\n%s", stdout)
			}
			if tc.wantCode == 0 && stderr != "" {
				t.Errorf("при успіху stderr має бути порожнім:\n%s", stderr)
			}
		})
	}
}

func TestSeedIsPassedToGenerator(t *testing.T) {
	src := good()
	code, _, stderr := exec(src, "analyze", "--count", "6", "--subject", "А", "--seed", "42")
	if code != 0 {
		t.Fatalf("код = %d, stderr: %s", code, stderr)
	}
	if src.seedArg == nil || *src.seedArg != 42 {
		t.Errorf("seed не передано генератору: %v", src.seedArg)
	}
}

func TestNoSeedUsesGenerate(t *testing.T) {
	src := good()
	exec(src, "analyze", "--count", "6", "--subject", "А")
	if src.seedArg != nil {
		t.Error("без --seed має викликатись Generate, а не GenerateWithSeed")
	}
}

func TestOutputHasNoANSIWhenNotTerminal(t *testing.T) {
	_, stdout, _ := exec(good(), "analyze", "--count", "6", "--subject", "А")
	if strings.Contains(stdout, "\033") {
		t.Error("вивід у буфер не повинен містити ANSI-кодів")
	}
}
