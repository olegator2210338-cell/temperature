package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/olegator2210338-cell/temperature/console/analyzer"
)

func renderFor(t *testing.T, city string, values []float64) string {
	t.Helper()
	s, err := analyzer.NewTemperatureSeries(city, values)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	meta := Meta{Origin: "generator", Mode: "offline", AcquiredAt: at, CreatedAt: at.Add(time.Hour)}
	if err := Render(&buf, s.Analyze(), meta); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestRenderContent(t *testing.T) {
	out := renderFor(t, "Вінниця", []float64{10, -5, 30, 25, 15, 10})
	for _, want := range []string{
		`lang="uk"`, "85.0 °C", "-5.0 °C", "30.0 °C", "14.17 °C",
		"<td>10.0</td><td>2</td>", "2026-12-28T10:00:00Z", "2026-12-28T11:00:00Z",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("немає %q", want)
		}
	}
}

func TestRenderNoRepeatsAndZeroCategory(t *testing.T) {
	out := renderFor(t, strings.Repeat("я", 100), []float64{1, 2, 3, 4, 5})
	for _, want := range []string{"Повторів немає", "<td>нижче 0</td><td>0</td>", strings.Repeat("я", 100)} {
		if !strings.Contains(out, want) {
			t.Errorf("немає %q", want)
		}
	}
}

func TestRenderEscapes(t *testing.T) {
	for _, city := range []string{`<b>Тест</b> & "дані"`, `<script>document.title='НЕБЕЗПЕЧНО'</script>`} {
		out := renderFor(t, city, []float64{1, 2, 3, 4, 5})
		if strings.Contains(out, "<b>") || strings.Contains(out, "<script") {
			t.Errorf("дані стали розміткою: %s", city)
		}
		if !strings.Contains(out, "&lt;") {
			t.Error("немає екранованого тексту")
		}
	}
}

func TestBrokenTemplateWritesNothing(t *testing.T) {
	for _, text := range []string{"{{", "початок {{.NoSuchField}}"} {
		var buf bytes.Buffer
		if err := render(&buf, text, view{}); err == nil || buf.Len() != 0 {
			t.Errorf("%q: err=%v, записано %d", text, err, buf.Len())
		}
	}
}
