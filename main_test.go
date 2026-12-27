package main

import (
	"io"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/temperature"
)

// Запускає main() з підставленим введенням і перевіряє вивід.
func TestProgramOutput(t *testing.T) {
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldIn, oldOut := os.Stdin, os.Stdout
	defer func() { os.Stdin, os.Stdout = oldIn, oldOut }()
	os.Stdin, os.Stdout = inR, outW

	// спочатку неправильна кількість і порожнє місто, потім правильні дані
	if _, err := io.WriteString(inW, "3\n10\n\nВінниця\n"); err != nil {
		t.Fatal(err)
	}
	inW.Close()

	result := make(chan string)
	go func() {
		data, _ := io.ReadAll(outR)
		result <- string(data)
	}()

	main()
	outW.Close()
	out := <-result

	for _, want := range []string{
		"введіть ціле число від 5 до 100",
		"порожній рядок заборонено",
		"місто Вінниця (10 діб)",
		"Кількість діб:  10",
		"однаковий результат: true",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("у виводі немає %q:\n%s", want, out)
		}
	}
}

func TestGeneratedValuesInRange(t *testing.T) {
	values, err := temperature.Generate(100, "Вінниця")
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range values {
		if math.IsNaN(v) || v < minAllowed || v > maxAllowed {
			t.Errorf("значення #%d = %v поза діапазоном", i+1, v)
		}
	}
}

func TestEmptyCityReturnsError(t *testing.T) {
	if _, err := temperature.Generate(10, ""); err == nil {
		t.Error("очікували ненульовий error для порожнього city")
	}
}

func TestSameSeedSameResult(t *testing.T) {
	a, err1 := temperature.GenerateWithSeed(20, "Вінниця", 42)
	b, err2 := temperature.GenerateWithSeed(20, "Вінниця", 42)
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	if len(a) != len(b) {
		t.Fatal("різна довжина")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("зрізи відрізняються на індексі %d", i)
		}
	}
}

func TestDifferentSeedChangesSomething(t *testing.T) {
	a, err1 := temperature.GenerateWithSeed(50, "Вінниця", 1)
	b, err2 := temperature.GenerateWithSeed(50, "Вінниця", 2)
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	diff := false
	for i := range a {
		if i < len(b) && a[i] != b[i] {
			diff = true
			break
		}
	}
	if !diff {
		t.Error("зміна seed не змінила жодного значення")
	}
}
