package Library

import "fmt"

// Book — данные о книге
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library — хранилище книг
type Library struct {
	Books map[string]Book
}

// NewLibrary — конструктор
func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

// AddBook — добавить книгу
func (l *Library) AddBook(book Book) {
	l.Books[book.ID] = book
}

// BorrowBook — взять книгу
func (l *Library) BorrowBook(id string) {
	book, exists := l.Books[id]
	if !exists {
		fmt.Println("Book not found")
		return
	}

	if book.IsBorrowed {
		fmt.Println("Book already borrowed")
		return
	}

	book.IsBorrowed = true
	l.Books[id] = book
}

// ReturnBook — вернуть книгу
func (l *Library) ReturnBook(id string) {
	book, exists := l.Books[id]
	if !exists {
		fmt.Println("Book not found")
		return
	}

	book.IsBorrowed = false
	l.Books[id] = book
}

// ListAvailableBooks — показать доступные книги
func (l *Library) ListAvailableBooks() {
	fmt.Println("Available books:")
	for _, book := range l.Books {
		if !book.IsBorrowed {
			fmt.Printf("- %s by %s\n", book.Title, book.Author)
		}
	}
}
