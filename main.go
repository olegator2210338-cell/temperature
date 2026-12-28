// Команда temp-analyzer — CLI-аналізатор середніх добових температур повітря.
//
// main.go відповідає за вибір підкоманди, читання прапорців, виклик
// предметного пакета analyzer, виведення результату та код завершення.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/temperature"
	"github.com/olegator2210338-cell/temperature/console/analyzer"
	"github.com/olegator2210338-cell/temperature/console/console"
	"github.com/olegator2210338-cell/temperature/console/dataset"
	"github.com/olegator2210338-cell/temperature/console/files"
	"github.com/olegator2210338-cell/temperature/console/report"
)

const (
	programName = "temp-analyzer"
	version     = "0.4.0"
	variantName = "Аналізатор середньої добової температури повітря (пакет temperature, °C)"
	// Впишіть сюди номер свого варіанта: він потрапляє в HTML-звіт.
	variantNumber = "не вказано"

	defaultInput = "dataset.json"

	exitOK    = 0
	exitData  = 1 // помилка генератора або аналізу даних
	exitUsage = 2 // помилка виклику або аргументів
)

const usageLines = `  ` + programName + ` analyze [--mode online] --count N --subject "Місто" [--seed S] [--save PATH] [--report PATH] [--no-color]
  ` + programName + ` analyze --mode offline [--input PATH] [--report PATH] [--no-color]
`

const helpText = programName + " — " + variantName + `

Використання:
` + usageLines + `  ` + programName + ` help
  ` + programName + ` version

Підкоманди:
  analyze   отримати набір (генератор або JSON-файл) і виконати аналіз
  help      показати цю довідку
  version   показати версію

Приклади:
  go run . -- analyze --count 20 --subject "Вінниця" --seed 42 --save dataset.json
  go run . -- analyze --mode offline --report report-offline.html
  go run . -- analyze --count 10 --subject=-Тест     (значення, що починається з "-")

Наявні файли не перезаписуються.
Коди завершення: 0 — успіх, 1 — помилка генератора, даних, читання чи запису,
2 — помилка аргументів.
`

const analyzeHelpText = `Використання:
` + usageLines + `
Параметри:
  --mode MODE     online (типово) або offline
  --count N       лише online, обов'язковий: кількість діб від 5 до 100
  --subject TEXT  лише online, обов'язковий: назва міста, 1..100 символів
  --seed S        лише online: ціле число для відтворюваної генерації
  --save PATH     лише online: зберегти набір у новий JSON-файл
  --input PATH    лише offline: вхідний JSON (типово ` + defaultInput + ` у поточному каталозі)
  --report PATH   створити новий HTML-звіт (обидва режими)
  --no-color      вимкнути кольори (за потреби вимикаються автоматично)

Наявні файли не перезаписуються, відсутні каталоги не створюються.
`

// now — годинник; тести підставляють фіксований час.
var now = time.Now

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

// options — перевірені параметри підкоманди analyze.
type options struct {
	mode, subject, save, input, report string
	count                              int
	seed                               *int64
	noColor                            bool
}

// parseOptions розбирає прапорці та перевіряє їх сумісність.
func parseOptions(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // діагностику друкуємо самі
	fs.StringVar(&o.mode, "mode", "online", "режим")
	fs.IntVar(&o.count, "count", 0, "кількість діб")
	fs.StringVar(&o.subject, "subject", "", "назва міста")
	seed := fs.Int64("seed", 0, "seed генератора")
	fs.StringVar(&o.save, "save", "", "новий JSON-файл")
	fs.StringVar(&o.input, "input", defaultInput, "вхідний JSON-файл")
	fs.StringVar(&o.report, "report", "", "новий HTML-звіт")
	fs.BoolVar(&o.noColor, "no-color", false, "вимкнути кольори")

	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("зайві аргументи: %q", fs.Args())
	}

	// Важливий сам факт передавання прапорця, а не його значення.
	given := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })

	var forbidden, required []string
	switch o.mode {
	case "online":
		forbidden, required = []string{"input"}, []string{"count", "subject"}
	case "offline":
		forbidden = []string{"count", "subject", "seed", "save"}
	default:
		return o, fmt.Errorf("невідомий режим %q (online або offline)", o.mode)
	}
	for _, name := range forbidden {
		if given[name] {
			return o, fmt.Errorf("параметр --%s несумісний з режимом %s", name, o.mode)
		}
	}
	for _, name := range required {
		if !given[name] {
			return o, fmt.Errorf("відсутній обов'язковий параметр --%s", name)
		}
	}
	for name, path := range map[string]string{"save": o.save, "input": o.input, "report": o.report} {
		if given[name] && path == "" {
			return o, fmt.Errorf("порожній шлях у --%s", name)
		}
	}
	if o.save != "" && o.report != "" && files.SamePath(o.save, o.report) {
		return o, errors.New("--save і --report вказують на той самий файл")
	}
	if given["seed"] {
		o.seed = seed
	}
	if o.mode == "online" {
		if err := analyzer.ValidateCount(o.count); err != nil {
			return o, err
		}
		city, err := analyzer.NormalizeSubject(o.subject)
		if err != nil {
			return o, err
		}
		o.subject = city
	}
	return o, nil
}

// generate отримує новий набір від генератора (режим online).
func generate(o options, src source) (dataset.Dataset, error) {
	var values []float64
	var err error
	if o.seed != nil {
		values, err = src.GenerateWithSeed(o.count, o.subject, *o.seed)
	} else {
		values, err = src.Generate(o.count, o.subject)
	}
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("помилка генератора: %w", err)
	}
	series, err := analyzer.NewTemperatureSeries(o.subject, values)
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("помилка даних: %w", err)
	}
	return dataset.Dataset{Series: series, Origin: dataset.OriginGenerator, AcquiredAt: now(), Seed: o.seed}, nil
}

// load читає набір із файла (режим offline). Генератор не викликається.
func load(path string) (dataset.Dataset, error) {
	data, err := files.ReadLimited(path, dataset.MaxBytes)
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("помилка читання: %w", err)
	}
	d, err := dataset.Decode(data)
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("помилка даних у %q: %w", path, err)
	}
	return d, nil
}

// export спершу готує обидва документи в пам'яті, а потім записує: JSON першим.
func export(o options, d dataset.Dataset, result analyzer.Report) error {
	var jsonData []byte
	var html bytes.Buffer
	var err error
	if o.save != "" {
		if jsonData, err = dataset.Encode(d); err != nil {
			return err
		}
	}
	if o.report != "" {
		err = report.Render(&html, result, report.Meta{
			VariantNumber: variantNumber, VariantName: variantName,
			Origin: d.Origin, Mode: o.mode, Seed: d.Seed,
			AcquiredAt: d.AcquiredAt, CreatedAt: now(),
		})
		if err != nil {
			return fmt.Errorf("помилка звіту: %w", err)
		}
	}
	if o.save != "" {
		if err := files.CreateNew(o.save, jsonData); err != nil {
			return fmt.Errorf("помилка запису JSON: %w", err)
		}
	}
	if o.report != "" {
		if err := files.CreateNew(o.report, html.Bytes()); err != nil {
			err = fmt.Errorf("помилка запису HTML: %w", err)
			if o.save != "" {
				err = fmt.Errorf("%w (JSON уже створено: %q)", err, o.save)
			}
			return err
		}
	}
	return nil
}

func runAnalyze(args []string, stdout, stderr io.Writer, src source) int {
	o, err := parseOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, analyzeHelpText)
		return exitOK
	}
	if err != nil {
		return usageError(stderr, err)
	}

	// Режими відрізняються лише джерелом; далі шлях спільний.
	var d dataset.Dataset
	if o.mode == "offline" {
		d, err = load(o.input)
	} else {
		d, err = generate(o, src)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitData
	}
	series := d.Series
	result := series.Analyze()

	newseries, err := series.WithTemperature(1, 30)
	if err != nil {
		fmt.Fprintf(stderr, "Надрукуйте новий series: помилка даних: %v\n", err)
		return exitData
	}

	if err := export(o, d, result); err != nil {
		fmt.Fprintln(stderr, err)
		return exitData
	}

	fmt.Fprintf(stdout, "Змінений список температур для міста %s:\n", newseries.City())
	for i, v := range newseries.Values() {
		fmt.Fprintf(stdout, "  доба %3d: %s\n", i+1, fmt.Sprintf("%6.1f %s", v, analyzer.Unit))
	}

	useColor := !o.noColor && os.Getenv("NO_COLOR") == "" && isTerminal(stdout)
	if err := console.Render(stdout, result, useColor); err != nil {
		fmt.Fprintf(stderr, "помилка виведення: %v\n", err)
		return exitData
	}
	if o.save != "" {
		fmt.Fprintf(stdout, "\nJSON збережено: %s\n", o.save)
	}
	if o.report != "" {
		fmt.Fprintf(stdout, "HTML-звіт збережено: %s\n", o.report)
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
