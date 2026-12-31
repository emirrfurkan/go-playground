// Hata sarmalama pratiği: %w, errors.Is ve errors.As.
//
// Kullanım: go run ./errwrap config.txt
// Dosya "anahtar=değer" satırlarından oluşur.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// ParseError hangi satırda neyin bozuk olduğunu taşıyan özel hata tipidir.
type ParseError struct {
	Line int
	Text string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("satır %d geçersiz: %q", e.Line, e.Text)
}

var ErrEmptyKey = errors.New("anahtar boş")

// Parse r'den anahtar=değer çiftlerini okur.
func Parse(r io.Reader) (map[string]string, error) {
	out := make(map[string]string)
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return nil, &ParseError{Line: n, Text: line}
		}
		k = strings.TrimSpace(k)
		if k == "" {
			return nil, fmt.Errorf("satır %d: %w", n, ErrEmptyKey)
		}
		out[k] = strings.TrimSpace(v)
	}
	return out, sc.Err()
}

// LoadFile dosyayı açar ve hatayı bağlam ekleyerek sarmalar.
func LoadFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("config yüklenemedi: %w", err)
	}
	defer f.Close()
	cfg, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s ayrıştırılamadı: %w", path, err)
	}
	return cfg, nil
}

func main() {
	path := "config.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	cfg, err := LoadFile(path)
	var pe *ParseError
	switch {
	case errors.Is(err, fs.ErrNotExist):
		fmt.Println("dosya yok:", err)
	case errors.As(err, &pe):
		fmt.Printf("format hatası (satır %d): %v\n", pe.Line, err)
	case errors.Is(err, ErrEmptyKey):
		fmt.Println("boş anahtar:", err)
	case err != nil:
		fmt.Println("beklenmeyen hata:", err)
	default:
		for k, v := range cfg {
			fmt.Printf("%s = %s\n", k, v)
		}
		return
	}
	os.Exit(1)
}
