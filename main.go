// Команда temp-analyzer — CLI-аналізатор середніх добових температур повітря.
//
// main.go відповідає за вибір підкоманди, читання прапорців, виклик
// предметного пакета analyzer, виведення результату та код завершення.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/temperature"
	"github.com/olegator2210338-cell/temperature/console/analyzer"
	"github.com/olegator2210338-cell/temperature/console/console"
)

const (
	programName = "temp-analyzer"
	version     = "0.3.0"
	variantName = "Аналізатор середньої добової температури повітря (пакет temperature, °C)"

	exitOK    = 0
	exitData  = 1 // помилка генератора або аналізу даних
	exitUsage = 2 // помилка виклику або аргументів
)

const helpText = programName + " — " + variantName + `

Використання:
  ` + programName + ` analyze --count N --subject "Місто" [--seed S] [--no-color]
  ` + programName + ` help
  ` + programName + ` version

Підкоманди:
  analyze   згенерувати значення й виконати аналіз
  help      показати цю довідку
  version   показати версію

Приклади:
  go run . -- analyze --count 20 --subject "Вінниця"
  go run . -- analyze --count 20 --subject "Вінниця" --seed 42
  go run . -- analyze --count 10 --subject=-Тест     (значення, що починається з "-")

Коди завершення: 0 — успіх, 1 — помилка даних, 2 — помилка аргументів.
`

const analyzeHelpText = `Використання: ` + programName + ` analyze --count N --subject "Місто" [--seed S] [--no-color]

Параметри:
  --count N       кількість діб, ціле від 5 до 100 (обов'язковий)
  --subject TEXT  назва міста, 1..100 символів (обов'язковий)
  --seed S        ціле число для відтворюваної генерації (необов'язковий)
  --no-color      вимкнути кольори (за потреби вимикаються автоматично)
`

// source — джерело даних. Інтерфейс дає змогу підставити тестову реалізацію.
type source interface {
	Generate(count int, city string) ([]float64, error)
	GenerateWithSeed(count int, city string, seed int64) ([]float64, error)
}

// tempSource передає виклики пакету temperature.
type tempSource struct{}

func (tempSource) Generate(count int, city string) ([]float64, error) {
	return temperature.Generate(count, city)
}

func (tempSource) GenerateWithSeed(count int, city string, seed int64) ([]float64, error) {
	return temperature.GenerateWithSeed(count, city, seed)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, tempSource{}))
}

// run виконує програму й повертає код завершення. Аргументи не передаються
// оболонці: вони лише розбираються пакетом flag.
func run(args []string, stdout, stderr io.Writer, src source) int {
	// `go run . -- analyze ...` передає програмі літеральний "--": пропускаємо його.
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprint(stderr, helpText)
		return exitUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, helpText)
		return exitOK
	case "version", "--version":
		fmt.Fprintf(stdout, "%s %s\n", programName, version)
		return exitOK
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr, src)
	default:
		fmt.Fprintf(stderr, "помилка: невідома підкоманда %q\nДовідка: %s help\n", args[0], programName)
		return exitUsage
	}
}

// usageError друкує помилку виклику у stderr та повертає код 2.
func usageError(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "помилка: %v\nДовідка: %s analyze -h\n", err, programName)
	return exitUsage
}

func runAnalyze(args []string, stdout, stderr io.Writer, src source) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // діагностику друкуємо самі
	count := fs.Int("count", 0, "кількість діб")
	subject := fs.String("subject", "", "назва міста")
	seed := fs.Int64("seed", 0, "seed генератора")
	noColor := fs.Bool("no-color", false, "вимкнути кольори")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, analyzeHelpText)
			return exitOK
		}
		return usageError(stderr, err)
	}
	if fs.NArg() > 0 {
		return usageError(stderr, fmt.Errorf("зайві аргументи: %q", fs.Args()))
	}

	given := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	for _, name := range []string{"count", "subject"} {
		if !given[name] {
			return usageError(stderr, fmt.Errorf("відсутній обов'язковий параметр --%s", name))
		}
	}

	// Перевірка аргументів до виклику генератора.
	if err := analyzer.ValidateCount(*count); err != nil {
		return usageError(stderr, err)
	}
	city, err := analyzer.NormalizeSubject(*subject)
	if err != nil {
		return usageError(stderr, err)
	}

	var values []float64
	if given["seed"] {
		values, err = src.GenerateWithSeed(*count, city, *seed)
	} else {
		values, err = src.Generate(*count, city)
	}
	if err != nil {
		fmt.Fprintf(stderr, "помилка генератора: %v\n", err)
		return exitData
	}

	series, err := analyzer.NewTemperatureSeries(city, values)
	if err != nil {
		fmt.Fprintf(stderr, "помилка даних: %v\n", err)
		return exitData
	}

	newseries, err := series.WithTemperature(1, 30)
	if err != nil {
		fmt.Fprintf(stderr, "Надрукуйте новий series: помилка даних: %v\n", err)
		return exitData
	}

	fmt.Fprintf(stdout, "Змінений спискок температур для міста %s:\n", newseries.City())
	for i, v := range newseries.Values() {
		fmt.Fprintf(stdout, "  доба %3d: %s\n", i+1, fmt.Sprintf("%6.1f %s", v, analyzer.Unit))
	}

	useColor := !*noColor && os.Getenv("NO_COLOR") == "" && isTerminal(stdout)
	if err := console.Render(stdout, series.Analyze(), useColor); err != nil {
		fmt.Fprintf(stderr, "помилка виведення: %v\n", err)
		return exitData
	}
	return exitOK
}

// isTerminal повідомляє, чи w є терміналом (а не файлом або конвеєром).
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
