package main

import (
	"errors"
	"fmt"
	"sort"

	"github.com/Ramin293/ap1-assignment1/task2/catalog"
)

func printBook(b catalog.Book) {
	status := "available"
	if !b.Available {
		status = "borrowed"
	}
	fmt.Printf("  #%d %-24s %-12s %d %s %v\n", b.ID, b.Title, b.Author, b.Year, status, b.Tags)
}

func addBook(store catalog.Store, b catalog.Book) {
	id, err := store.Add(b)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("added", id, b.Title)
}

func main() {
	var store catalog.Store = catalog.NewMemoryStore()

	tags := []string{"go", "beginner"}
	addBook(store, catalog.Book{Title: "The Gopher's Handbook", Author: "A. Gopher", Year: 2026, Tags: tags})
	addBook(store, catalog.Book{Title: "Web Apps with Gin", Author: "D. Coder", Year: 2024, Tags: []string{"go", "web"}})
	addBook(store, catalog.Book{Title: "", Author: "Nobody", Year: 2020})
	addBook(store, catalog.Book{Title: "Concurrency in Practice", Author: "A. Gopher", Year: 2019, Tags: []string{"go", "concurrency"}})
	addBook(store, catalog.Book{Title: "SQL for Everyone", Author: "B. Data", Year: 2021, Tags: []string{"databases"}})

	tags[0] = "CHANGED"

	fmt.Println("list:")
	for _, b := range store.List() {
		printBook(b)
	}

	query := "gopher"
	fmt.Printf("search %q:\n", query)
	for _, b := range catalog.Search(store, query) {
		printBook(b)
	}

	index := catalog.TagIndex(store)
	var tagNames []string
	for tag := range index {
		tagNames = append(tagNames, tag)
	}
	sort.Strings(tagNames)
	for _, tag := range tagNames {
		fmt.Printf("tag %-11s %v\n", tag, index[tag])
	}

	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("return 2:", catalog.Return(store, 2))
	fmt.Println("delete 4:", store.Delete(4))

	_, err := store.Get(4)
	fmt.Printf("get 4: %v | is ErrNotFound: %v\n", err, errors.Is(err, catalog.ErrNotFound))

		fmt.Println("borrow 9:", catalog.Borrow(store, 9))

	fmt.Println("final list:")
	for _, b := range store.List() {
		printBook(b)
	}
}
