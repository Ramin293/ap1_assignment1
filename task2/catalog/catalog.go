package catalog

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var ErrNotFound = errors.New("book not found")

const (
	MinYear = 1450
	MaxYear = 2026
)

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book
	Update(b Book) error
	Delete(id int) error
}

type MemoryStore struct {
	books  map[int]*Book
	nextID int
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		books:  make(map[int]*Book),
		nextID: 1,
	}
}

func copyTags(tags []string) []string {
	if tags == nil {
		return nil
	}
	result := make([]string, len(tags))
	copy(result, tags)
	return result
}

func validate(b Book) error {
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("author must not be empty")
	}
	if b.Year < MinYear || b.Year > MaxYear {
		return fmt.Errorf("year must be between %d and %d", MinYear, MaxYear)
	}
	return nil
}

func (m *MemoryStore) Add(b Book) (int, error) {
	if err := validate(b); err != nil {
		return 0, fmt.Errorf("add: %w", err)
	}

	b.ID = m.nextID
	m.nextID++
	b.Available = true
	b.Tags = copyTags(b.Tags)

	m.books[b.ID] = &b
	return b.ID, nil
}

func (m *MemoryStore) Get(id int) (Book, error) {
	book, ok := m.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}

	result := *book
	result.Tags = copyTags(book.Tags)
	return result, nil
}

func (m *MemoryStore) List() []Book {
	list := make([]Book, 0, len(m.books))
	for _, book := range m.books {
		b := *book
		b.Tags = copyTags(book.Tags)
		list = append(list, b)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})
	return list
}

func (m *MemoryStore) Update(b Book) error {
	if _, ok := m.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	if err := validate(b); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	b.Tags = copyTags(b.Tags)
	m.books[b.ID] = &b
	return nil
}

func (m *MemoryStore) Delete(id int) error {
	if _, ok := m.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(m.books, id)
	return nil
}

func Search(s Store, query string) []Book {
	q := strings.ToLower(query)
	var result []Book

	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), q) || strings.Contains(strings.ToLower(b.Author), q) {
			result = append(result, b)
		}
	}
	return result
}

func TagIndex(s Store) map[string][]int {
	index := make(map[string][]int)
	for _, b := range s.List() {
		for _, tag := range b.Tags {
			index[tag] = append(index[tag], b.ID)
		}
	}
	return index
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}

	b.Available = false
	return s.Update(b)
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available  {
		return fmt.Errorf("return: book %d is not borrowed", id)
	}

	b.Available = true
	return s.Update(b)
}
