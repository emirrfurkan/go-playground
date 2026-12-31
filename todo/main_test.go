package main

import (
	"errors"
	"testing"
)

func TestStore(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(s *Store) error
		wantLen int
		wantErr error
	}{
		{
			name:    "ekleme",
			setup:   func(s *Store) error { _, err := s.Add("a"); return err },
			wantLen: 1,
		},
		{
			name:    "boş başlık reddedilir",
			setup:   func(s *Store) error { _, err := s.Add("   "); return err },
			wantLen: 0,
			wantErr: errors.New("any"),
		},
		{
			name: "silme",
			setup: func(s *Store) error {
				t, _ := s.Add("a")
				return s.Remove(t.ID)
			},
			wantLen: 0,
		},
		{
			name:    "olmayanı tamamlama",
			setup:   func(s *Store) error { return s.Complete(42) },
			wantErr: ErrNotFound,
		},
		{
			name:    "olmayanı silme",
			setup:   func(s *Store) error { return s.Remove(42) },
			wantErr: ErrNotFound,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewStore()
			err := tc.setup(s)
			switch {
			case tc.wantErr == nil && err != nil:
				t.Fatalf("beklenmeyen hata: %v", err)
			case tc.wantErr != nil && err == nil:
				t.Fatalf("hata bekleniyordu")
			case errors.Is(tc.wantErr, ErrNotFound) && !errors.Is(err, ErrNotFound):
				t.Fatalf("ErrNotFound bekleniyordu, gelen: %v", err)
			}
			if got := len(s.List()); got != tc.wantLen {
				t.Fatalf("len = %d, beklenen %d", got, tc.wantLen)
			}
		})
	}
}

func TestListSorted(t *testing.T) {
	s := NewStore()
	for _, title := range []string{"c", "a", "b"} {
		s.Add(title)
	}
	_ = s.Complete(2)
	list := s.List()
	for i, task := range list {
		if task.ID != i+1 {
			t.Fatalf("sıra bozuk: %+v", list)
		}
	}
	if !list[1].Done {
		t.Fatal("#2 tamamlanmış olmalı")
	}
}
