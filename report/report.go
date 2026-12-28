// Package report формує самодостатній HTML-звіт через html/template.
package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"time"

	"github.com/olegator2210338-cell/temperature/console/analyzer"
)

//go:embed report.html
var page string

// Meta — відомості про набір і запуск, які не обчислюються з ряду.
type Meta struct {
	VariantNumber, VariantName, Origin, Mode string
	AcquiredAt, CreatedAt                    time.Time
	Seed                                     *int64
}

type value struct {
	Day, Level     int
	Text, Category string
}

type category struct {
	Level, Count int
	Name, Range  string
}

type repeat struct {
	Value string
	Count int
}

// view — структура представлення: усі числа вже відформатовані.
type view struct {
	VariantNumber, VariantName, City, Origin, Mode, Seed string
	AcquiredAt, CreatedAt                                string
	Unit, Sum, Min, Max, Avg                             string
	Count                                                int
	Values                                               []value
	Categories                                           []category
	Repeats                                              []repeat
}

func newView(r analyzer.Report, m Meta) view {
	one := func(v float64) string { return fmt.Sprintf("%.1f", v) }
	v := view{
		VariantNumber: m.VariantNumber, VariantName: m.VariantName, City: r.City,
		Origin: m.Origin, Mode: m.Mode, Seed: "не задано",
		AcquiredAt: m.AcquiredAt.Format(time.RFC3339),
		CreatedAt:  m.CreatedAt.Format(time.RFC3339),
		Unit:       analyzer.Unit,
		Count:      r.Stats.Count,
		Sum:        one(r.Stats.Sum), Min: one(r.Stats.Min), Max: one(r.Stats.Max),
		Avg: fmt.Sprintf("%.2f", r.Stats.Avg),
	}
	if m.Seed != nil {
		v.Seed = fmt.Sprint(*m.Seed)
	}
	for i, x := range r.Values {
		c := analyzer.Categorize(x)
		v.Values = append(v.Values, value{Day: i + 1, Level: int(c), Text: one(x), Category: c.String()})
	}
	for _, c := range r.Categories {
		v.Categories = append(v.Categories, category{
			Level: int(c.Category), Count: c.Count,
			Name: c.Category.String(), Range: c.Category.Range(),
		})
	}
	for _, x := range r.Repeats { // уже відсортовані за зростанням
		v.Repeats = append(v.Repeats, repeat{Value: one(x.Value), Count: x.Count})
	}
	return v
}

// Render записує звіт у w. Якщо шаблон не виконується, у w нічого не потрапляє.
func Render(w io.Writer, r analyzer.Report, m Meta) error {
	return render(w, page, newView(r, m))
}

func render(w io.Writer, text string, data view) error {
	t, err := template.New("report").Parse(text)
	if err != nil {
		return fmt.Errorf("розбір шаблону: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return fmt.Errorf("виконання шаблону: %w", err)
	}
	if _, err := w.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("запис звіту: %w", err)
	}
	return nil
}
