package dataset

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/olegator2210338-cell/temperature/console/analyzer"
)

const valid = `{"schema_version":1,"variant":"temperature","city":"Вінниця","unit":"°C",` +
	`"origin":"generator","acquired_at":"2026-12-28T10:00:00+02:00","values":[10,-5,30,25,15,10]}`

func TestRoundTrip(t *testing.T) {
	zero := int64(0)
	for _, seed := range []*int64{nil, &zero} {
		s, err := analyzer.NewTemperatureSeries("Вінниця", []float64{10.123456, -5, 30, 25, 15, 10.123456})
		if err != nil {
			t.Fatal(err)
		}
		at := time.Date(2026, 12, 28, 10, 0, 0, 5, time.FixedZone("", 2*3600))
		data, err := Encode(Dataset{Series: s, Origin: OriginGenerator, AcquiredAt: at, Seed: seed})
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.Series.Analyze(), s.Analyze()) || !got.AcquiredAt.Equal(at) ||
			!reflect.DeepEqual(got.Seed, seed) || got.Origin != OriginGenerator {
			t.Errorf("набір змінився: %+v", got)
		}
	}
}

func TestDecodeAcceptsTrailingSpace(t *testing.T) {
	if _, err := Decode([]byte(valid + " \n\t")); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeRejects(t *testing.T) {
	with := func(old, new string) string { return strings.Replace(valid, old, new, 1) }
	tests := map[string]string{
		"порожній файл":      "",
		"зламаний":           valid[:40],
		"масив":              "[1]",
		"другий документ":    valid + "{}",
		"сторонній текст":    valid + " x",
		"невідоме поле":      with(`{`, `{"avg":1,`),
		"повторне поле":      with(`{`, `{"city":"А",`),
		"інший регістр":      with(`"city"`, `"City"`),
		"версія":             with(`"schema_version":1`, `"schema_version":2`),
		"варіант":            with(`"temperature"`, `"wind"`),
		"одиниці":            with(`°C`, `°F`),
		"походження":         with(`"generator"`, `"manual"`),
		"немає міста":        with(`"city":"Вінниця",`, ""),
		"порожнє місто":      with(`Вінниця`, "  "),
		"час":                with(`2026-12-28T10:00:00+02:00`, "28.12.2026"),
		"час без поясу":      with(`+02:00`, ""),
		"тип":                with(`[10,`, `["10",`),
		"null у значеннях":   with(`[10,`, `[null,`),
		"seed null":          with(`{`, `{"seed":null,`),
		"seed дробовий":      with(`{`, `{"seed":1.5,`),
		"діапазон":           with(`30,`, `45.1,`),
		"переповнення числа": with(`30,`, `1e999,`),
		"4 значення":         with(`[10,-5,30,25,15,10]`, `[1,2,3,4]`),
		"101 значення":       with(`[10,-5,30,25,15,10]`, "["+strings.Repeat("1,", 100)+"1]"),
		"понад 1 MiB":        valid + strings.Repeat(" ", MaxBytes),
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Decode([]byte(input)); !errors.Is(err, ErrInvalid) {
				t.Errorf("помилка = %v, очікували ErrInvalid", err)
			}
		})
	}
}

func TestDecodeCountBounds(t *testing.T) {
	for _, n := range []int{5, 100} {
		list := "[" + strings.Repeat("1,", n-1) + "1]"
		if _, err := Decode([]byte(strings.Replace(valid, "[10,-5,30,25,15,10]", list, 1))); err != nil {
			t.Errorf("%d значень: %v", n, err)
		}
	}
}

func TestInvalidSamples(t *testing.T) {
	paths, err := filepath.Glob("../testdata/invalid/*.json")
	if err != nil || len(paths) == 0 {
		t.Fatalf("немає прикладів: %v", err)
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Decode(data); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: помилка = %v", p, err)
		}
	}
}
