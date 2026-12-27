package console

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olegator2210338-cell/temperature/console/analyzer"
)

func sampleReport(t *testing.T) analyzer.Report {
	t.Helper()
	s, err := analyzer.NewTemperatureSeries("Вінниця", []float64{10, -5, 30, 25, 15, 10})
	if err != nil {
		t.Fatal(err)
	}
	return s.Analyze()
}

func TestRenderPlain(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, sampleReport(t), false); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		"місто Вінниця (6 діб)",
		"Кількість діб:  6",
		"Сума температур: 85.0 °C",
		"Найхолодніше:   -5.0 °C",
		"Найтепліше:     30.0 °C",
		"Середнє:        14.17 °C",
		"10.0 °C — 2 раз(и)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("у виводі немає %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\033") {
		t.Error("режим без кольорів містить ANSI-послідовності")
	}
}

func TestRenderCategoryOrder(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, sampleReport(t), false); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	last := -1
	for _, name := range []string{"мороз", "прохолодно", "комфортно", "спекотно"} {
		i := strings.Index(out, "  "+name)
		if i <= last {
			t.Errorf("категорія %q виведена не в заданому порядку", name)
		}
		last = i
	}
}

func TestRenderColor(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, sampleReport(t), true); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, colorBlue) || !strings.Contains(out, colorRed) {
		t.Error("очікували синій для морозу та червоний для спеки")
	}
}

func TestRenderNoRepeats(t *testing.T) {
	s, err := analyzer.NewTemperatureSeries("Вінниця", []float64{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Render(&buf, s.Analyze(), false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "повторів немає") {
		t.Errorf("очікували «повторів немає»:\n%s", buf.String())
	}
}
