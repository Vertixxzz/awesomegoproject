package main

import (
	"fmt"

	"awesomeProject/Bank"
	"awesomeProject/Company"
	"awesomeProject/Library"
	"awesomeProject/Shapes"
)

func main() {
	// ===== Shapes =====
	fmt.Println("=== Shapes ===")

	shapes := []Shapes.Shape{
		Shapes.Rectangle{Width: 3, Height: 4},
		Shapes.Circle{Radius: 5},
		Shapes.Square{Side: 2},
		Shapes.Triangle{A: 3, B: 4, C: 5},
	}

	for _, shape := range shapes {
		fmt.Printf("Area: %.2f, Perimeter: %.2f\n",
			shape.Area(), shape.Perimeter())
	}

	// ===== Library =====
	fmt.Println("\n=== Library ===")

	lib := Library.NewLibrary()

	lib.AddBook(Library.Book{
		ID:     "1",
		Title:  "1984",
		Author: "George Orwell",
	})

	lib.AddBook(Library.Book{
		ID:     "2",
		Title:  "The Hobbit",
		Author: "J.R.R. Tolkien",
	})

	lib.ListAvailableBooks()
	lib.BorrowBook("1")
	lib.ListAvailableBooks()
	lib.ReturnBook("1")
	lib.ListAvailableBooks()

	// ===== Company =====
	fmt.Println("\n=== Company ===")

	company := Company.NewCompany()

	company.AddEmployee(1, Company.FullTimeEmployee{
		ID:     1,
		Name:   "Alice",
		Salary: 5000,
	})

	company.AddEmployee(2, Company.PartTimeEmployee{
		ID:         2,
		Name:       "Bob",
		HourlyRate: 20,
		Hours:      80,
	})

	company.ListEmployees()

	// ===== Bank =====
	fmt.Println("\n=== Bank ===")

	account := Bank.BankAccount{
		Owner: "Alex",
	}

	account.Deposit(1000)
	account.Withdraw(250)
	account.Deposit(500)

	fmt.Println("Balance:", account.GetBalance())
	account.PrintTransactions()
}
