// Komut satırı yapılacaklar listesi: struct + slice + map pratiği.
//
// Kullanım:
//
//	go run ./todo add "Süt al"
//	go run ./todo list
//	go run ./todo done 1
//	go run ./todo remove 1
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Task tek bir yapılacak işi temsil eder.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Store görevleri ID'ye göre map'te tutar.
type Store struct {
	NextID int           `json:"next_id"`
	Tasks  map[int]*Task `json:"tasks"`
}

var ErrNotFound = errors.New("görev bulunamadı")

func NewStore() *Store {
	return &Store{NextID: 1, Tasks: make(map[int]*Task)}
}

func (s *Store) Add(title string) (*Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("başlık boş olamaz")
	}
	t := &Task{ID: s.NextID, Title: title}
	s.Tasks[t.ID] = t
	s.NextID++
	return t, nil
}

func (s *Store) Complete(id int) error {
	t, ok := s.Tasks[id]
	if !ok {
		return fmt.Errorf("complete %d: %w", id, ErrNotFound)
	}
	t.Done = true
	return nil
}

func (s *Store) Remove(id int) error {
	if _, ok := s.Tasks[id]; !ok {
		return fmt.Errorf("remove %d: %w", id, ErrNotFound)
	}
	delete(s.Tasks, id)
	return nil
}

// List görevleri ID sırasına göre slice olarak döner (map sırasız olduğu için).
func (s *Store) List() []Task {
	out := make([]Task, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

const dbFile = "todo.json"

func load() (*Store, error) {
	b, err := os.ReadFile(dbFile)
	if errors.Is(err, os.ErrNotExist) {
		return NewStore(), nil
	}
	if err != nil {
		return nil, err
	}
	s := NewStore()
	if err := json.Unmarshal(b, s); err != nil {
		return nil, fmt.Errorf("todo.json okunamadı: %w", err)
	}
	return s, nil
}

func save(s *Store) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dbFile, b, 0o644)
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("kullanım: todo [add <başlık> | list | done <id> | remove <id>]")
	}
	s, err := load()
	if err != nil {
		return err
	}
	switch args[0] {
	case "add":
		t, err := s.Add(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		fmt.Printf("eklendi: #%d %s\n", t.ID, t.Title)
	case "list":
		for _, t := range s.List() {
			mark := " "
			if t.Done {
				mark = "x"
			}
			fmt.Printf("[%s] #%d %s\n", mark, t.ID, t.Title)
		}
		return nil
	case "done", "remove":
		if len(args) < 2 {
			return errors.New("id gerekli")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("geçersiz id %q: %w", args[1], err)
		}
		if args[0] == "done" {
			err = s.Complete(id)
		} else {
			err = s.Remove(id)
		}
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("bilinmeyen komut: %s", args[0])
	}
	return save(s)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "hata:", err)
		os.Exit(1)
	}
}
