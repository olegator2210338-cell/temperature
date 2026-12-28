package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// countingSource рахує виклики генератора.
type countingSource struct{ calls int }

func (c *countingSource) Generate(int, string) ([]float64, error) {
	c.calls++
	return good().values, nil
}

func (c *countingSource) GenerateWithSeed(n int, s string, _ int64) ([]float64, error) {
	return c.Generate(n, s)
}

func TestOnlineSaveThenOffline(t *testing.T) {
	old := now
	defer func() { now = old }()
	now = func() time.Time { return time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC) }

	t.Chdir(t.TempDir())
	code, online, stderr := exec(good(), "analyze", "--count", "6", "--subject", "Вінниця",
		"--save", "dataset.json", "--report", "online.html")
	if code != 0 {
		t.Fatal(code, stderr)
	}

	src := &countingSource{}
	for _, args := range [][]string{
		{"analyze", "--mode", "offline", "--report", "offline.html"},
		{"analyze", "--mode", "offline", "--input", "dataset.json"},
	} {
		code, offline, stderr := exec(src, args...)
		if code != 0 {
			t.Fatal(code, stderr)
		}
		// результат аналізу однаковий (без повідомлень про збережені файли)
		a, _, _ := strings.Cut(online, "\nJSON збережено")
		b, _, _ := strings.Cut(offline, "HTML-звіт збережено")
		if strings.TrimSpace(a) != strings.TrimSpace(b) {
			t.Errorf("результати відрізняються:\n%s\n---\n%s", a, b)
		}
	}
	if src.calls != 0 {
		t.Errorf("offline викликав генератор %d раз(и)", src.calls)
	}
}

func TestIncompatibleFlags(t *testing.T) {
	online := []string{"analyze", "--count", "6", "--subject", "А"}
	offline := []string{"analyze", "--mode", "offline"}
	tests := [][]string{
		append(online, "--input", "x"),
		append(online, "--mode", "other"),
		append(online, "--save", ""),
		append(online, "--report="),
		append(online, "--save", "same", "--report", "./same"),
		append(offline, "--count", "0"),
		append(offline, "--subject", ""),
		append(offline, "--seed", "0"),
		append(offline, "--save", "s.json"),
		append(offline, "--input", ""),
	}
	for _, args := range tests {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Chdir(t.TempDir())
			src := &countingSource{}
			code, stdout, _ := exec(src, args...)
			entries, _ := os.ReadDir(".")
			if code != 2 || stdout != "" || src.calls != 0 || len(entries) != 0 {
				t.Errorf("код=%d calls=%d файлів=%d", code, src.calls, len(entries))
			}
		})
	}
}

func TestOfflineMissingInput(t *testing.T) {
	t.Chdir(t.TempDir())
	src := &countingSource{}
	code, stdout, _ := exec(src, "analyze", "--mode", "offline")
	if code != 1 || stdout != "" || src.calls != 0 {
		t.Errorf("код=%d calls=%d stdout=%q", code, src.calls, stdout)
	}
}

func TestHTMLFailureReportsSavedJSON(t *testing.T) {
	dir := t.TempDir()
	saved := filepath.Join(dir, "d.json")
	code, stdout, stderr := exec(good(), "analyze", "--count", "6", "--subject", "А",
		"--save", saved, "--report", filepath.Join(dir, "none", "r.html"))
	if code != 1 || stdout != "" || !strings.Contains(stderr, "JSON уже створено") {
		t.Errorf("код=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if _, err := os.Stat(saved); err != nil {
		t.Error(err)
	}
}
