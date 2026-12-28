// Package files відповідає за обмежене читання та створення нових файлів.
package files

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrTooLarge — файл перевищує дозволений розмір.
var ErrTooLarge = errors.New("файл завеликий")

// ReadLimited читає звичайний файл, не більше limit байтів. Перевіряється
// фактично прочитаний обсяг, а не розмір з метаданих.
func ReadLimited(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("відкриття %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%q не є звичайним файлом", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("відкриття %q: %w", path, err)
	}
	defer f.Close() // файл лише читається
	data, err := readAll(f, limit)
	if err != nil {
		return nil, fmt.Errorf("читання %q: %w", path, err)
	}
	return data, nil
}

func readAll(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: більше %d байтів", ErrTooLarge, limit)
	}
	return data, nil
}

// CreateNew створює новий файл і записує data. Наявний файл не замінюється
// (O_EXCL). Батьківські каталоги не створюються.
func CreateNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("створення %q: %w", path, err)
	}
	return writeAndClose(f, data, func() error { return os.Remove(path) })
}

// writeAndClose записує й закриває файл; у разі збою прибирає неповний файл.
func writeAndClose(w io.WriteCloser, data []byte, remove func() error) error {
	_, werr := w.Write(data)
	err := errors.Join(werr, w.Close())
	if err == nil {
		return nil
	}
	if rerr := remove(); rerr != nil {
		err = errors.Join(err, fmt.Errorf("не вдалося прибрати неповний файл: %w", rerr))
	}
	return fmt.Errorf("запис файла: %w", err)
}

// SamePath повідомляє, чи два шляхи вказують на одне місце.
func SamePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		absA, absB = filepath.Clean(a), filepath.Clean(b)
	}
	equal := func(x, y string) bool {
		if runtime.GOOS == "windows" {
			return strings.EqualFold(x, y)
		}
		return x == y
	}
	if equal(absA, absB) {
		return true
	}
	// той самий каталог, досягнутий різними шляхами (посиланнями)
	dirA, errA := os.Stat(filepath.Dir(absA))
	dirB, errB := os.Stat(filepath.Dir(absB))
	return errA == nil && errB == nil && os.SameFile(dirA, dirB) &&
		equal(filepath.Base(absA), filepath.Base(absB))
}
