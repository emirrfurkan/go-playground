package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		want     map[string]string
		wantLine int // ParseError beklenen satır (0 = yok)
		wantIs   error
	}{
		{name: "geçerli", input: "a=1\n# yorum\n\nb = 2", want: map[string]string{"a": "1", "b": "2"}},
		{name: "eşittir yok", input: "a=1\nbozuk", wantLine: 2},
		{name: "boş anahtar", input: "=x", wantIs: ErrEmptyKey},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tc.input))
			var pe *ParseError
			switch {
			case tc.wantLine != 0:
				if !errors.As(err, &pe) || pe.Line != tc.wantLine {
					t.Fatalf("satır %d için ParseError bekleniyordu, gelen %v", tc.wantLine, err)
				}
				return
			case tc.wantIs != nil:
				if !errors.Is(err, tc.wantIs) {
					t.Fatalf("%v bekleniyordu, gelen %v", tc.wantIs, err)
				}
				return
			case err != nil:
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Fatalf("%s = %q, beklenen %q", k, got[k], v)
				}
			}
		})
	}
}

func TestLoadFileWrapping(t *testing.T) {
	_, err := LoadFile(filepath.Join(t.TempDir(), "yok.txt"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("sarmalanmış ErrNotExist bekleniyordu: %v", err)
	}

	p := filepath.Join(t.TempDir(), "bad.txt")
	os.WriteFile(p, []byte("ok=1\nbozuk\n"), 0o644)
	_, err = LoadFile(p)
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Line != 2 {
		t.Fatalf("iki kat sarmalanmış ParseError bekleniyordu: %v", err)
	}
}
