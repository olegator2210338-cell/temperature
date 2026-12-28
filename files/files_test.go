package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateNewKeepsExisting(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.json")
	if err := CreateNew(p, []byte("old")); err != nil {
		t.Fatal(err)
	}
	if err := CreateNew(p, []byte("new")); !errors.Is(err, fs.ErrExist) {
		t.Errorf("помилка = %v, очікували ErrExist", err)
	}
	if got, _ := os.ReadFile(p); string(got) != "old" {
		t.Errorf("файл змінено: %q", got)
	}
}

func TestCreateNewMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "none")
	if err := CreateNew(filepath.Join(dir, "a"), nil); err == nil {
		t.Error("очікували помилку")
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Error("каталог не має створюватися")
	}
}

type failing struct{ write, close error }

func (f failing) Write(p []byte) (int, error) { return 0, f.write }
func (f failing) Close() error                { return f.close }

func TestWriteFailureRemovesFile(t *testing.T) {
	boom, cleanup := errors.New("збій"), errors.New("прибирання")
	for _, w := range []failing{{write: boom}, {close: boom}} {
		removed := false
		err := writeAndClose(w, []byte("x"), func() error { removed = true; return cleanup })
		if !removed || !errors.Is(err, boom) || !errors.Is(err, cleanup) {
			t.Errorf("removed=%v err=%v", removed, err)
		}
	}
}

func TestReadLimited(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a")
	if err := os.WriteFile(p, []byte(strings.Repeat("x", 10)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadLimited(p, 10); err != nil {
		t.Error(err)
	}
	if _, err := ReadLimited(p, 9); !errors.Is(err, ErrTooLarge) {
		t.Errorf("помилка = %v", err)
	}
	for _, bad := range []string{dir, filepath.Join(dir, "none")} {
		if _, err := ReadLimited(bad, 10); err == nil {
			t.Errorf("%s: очікували помилку", bad)
		}
	}
}
