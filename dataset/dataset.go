// Package dataset описує JSON-формат збереженого набору: кодування, строге
// декодування та перевірку. Похідні показники не зберігаються — після
// читання вони обчислюються заново пакетом analyzer.
package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
	"unicode/utf8"

	"github.com/olegator2210338-cell/temperature/console/analyzer"
)

const (
	SchemaVersion   = 1
	Variant         = "temperature"
	OriginGenerator = "generator"
	MaxBytes        = 1 << 20 // 1 MiB
)

// ErrInvalid — вміст не відповідає контракту. Перевіряйте через errors.Is.
var ErrInvalid = errors.New("некоректний набір даних")

// Dataset — перевірені первинні дані разом із відомостями про походження.
type Dataset struct {
	Series     analyzer.TemperatureSeries
	Origin     string
	AcquiredAt time.Time
	Seed       *int64 // nil — seed явно не задавали
}

type file struct {
	SchemaVersion int       `json:"schema_version"`
	Variant       string    `json:"variant"`
	City          string    `json:"city"`
	Unit          string    `json:"unit"`
	Origin        string    `json:"origin"`
	AcquiredAt    string    `json:"acquired_at"`
	Seed          *int64    `json:"seed,omitempty"`
	Values        []float64 `json:"values"`
}

// Encode повертає JSON-документ набору.
func Encode(d Dataset) ([]byte, error) {
	data, err := json.MarshalIndent(file{
		SchemaVersion: SchemaVersion,
		Variant:       Variant,
		City:          d.Series.City(),
		Unit:          analyzer.Unit,
		Origin:        d.Origin,
		AcquiredAt:    d.AcquiredAt.Format(time.RFC3339Nano),
		Seed:          d.Seed,
		Values:        d.Series.Values(),
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("кодування JSON: %w", err)
	}
	return append(data, '\n'), nil
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

// fields читає рівно один JSON-об'єкт. Імена полів порівнюються точно
// (з урахуванням регістру), повторні й невідомі поля відхиляються.
func fields(data []byte) (map[string]json.RawMessage, error) {
	known := map[string]bool{
		"schema_version": true, "variant": true, "city": true, "unit": true,
		"origin": true, "acquired_at": true, "seed": true, "values": true,
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, invalid("не JSON: %v", err)
	}
	if tok != json.Delim('{') {
		return nil, invalid("очікувався JSON-об'єкт")
	}
	res := make(map[string]json.RawMessage)
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, invalid("пошкоджений JSON: %v", err)
		}
		name, ok := tok.(string)
		if !ok || !known[name] {
			return nil, invalid("невідоме поле %q", tok)
		}
		if _, dup := res[name]; dup {
			return nil, invalid("поле %q повторюється", name)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, invalid("поле %q: %v", name, err)
		}
		res[name] = raw
	}
	if _, err := dec.Token(); err != nil { // закривальна дужка
		return nil, invalid("пошкоджений JSON: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, invalid("після JSON-документа є зайві дані")
	}
	return res, nil
}

// field декодує обов'язкове поле; null не приймається.
func field(m map[string]json.RawMessage, name string, dst any) error {
	raw, ok := m[name]
	if !ok {
		return invalid("відсутнє обов'язкове поле %q", name)
	}
	if string(raw) == "null" {
		return invalid("поле %q не може бути null", name)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return invalid("поле %q: %v", name, err)
	}
	return nil
}

// Decode розбирає та повністю перевіряє JSON-документ.
func Decode(data []byte) (Dataset, error) {
	var none Dataset
	if len(data) > MaxBytes {
		return none, invalid("розмір перевищує %d байтів", MaxBytes)
	}
	if !utf8.Valid(data) {
		return none, invalid("файл не в кодуванні UTF-8")
	}
	m, err := fields(data)
	if err != nil {
		return none, err
	}

	var f file
	var values []*float64 // вказівники дають змогу відхилити null у масиві
	for _, x := range []struct {
		name string
		dst  any
	}{
		{"schema_version", &f.SchemaVersion}, {"variant", &f.Variant},
		{"city", &f.City}, {"unit", &f.Unit}, {"origin", &f.Origin},
		{"acquired_at", &f.AcquiredAt}, {"values", &values},
	} {
		if err := field(m, x.name, x.dst); err != nil {
			return none, err
		}
	}
	if _, ok := m["seed"]; ok {
		f.Seed = new(int64)
		if err := field(m, "seed", f.Seed); err != nil {
			return none, err
		}
	}

	switch {
	case f.SchemaVersion != SchemaVersion:
		return none, invalid("непідтримувана версія схеми %d", f.SchemaVersion)
	case f.Variant != Variant:
		return none, invalid("набір іншого варіанта %q", f.Variant)
	case f.Unit != analyzer.Unit:
		return none, invalid("невідомі одиниці %q", f.Unit)
	case f.Origin != OriginGenerator:
		return none, invalid("невідоме походження %q", f.Origin)
	}
	acquired, err := time.Parse(time.RFC3339, f.AcquiredAt)
	if err != nil || acquired.IsZero() {
		return none, invalid("некоректний час %q (потрібен RFC 3339)", f.AcquiredAt)
	}
	for i, v := range values {
		if v == nil {
			return none, invalid("значення #%d дорівнює null", i+1)
		}
		f.Values = append(f.Values, *v)
	}
	series, err := analyzer.NewTemperatureSeries(f.City, f.Values)
	if err != nil {
		return none, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return Dataset{Series: series, Origin: f.Origin, AcquiredAt: acquired, Seed: f.Seed}, nil
}
