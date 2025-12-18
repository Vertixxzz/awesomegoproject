package Bank

import "fmt"

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	Owner        string
	Balance      float64
	Transactions []Transaction
}

func (b *BankAccount) Deposit(amount float64) {
	if amount <= 0 {
		fmt.Println("Invalid deposit amount")
		return
	}

	b.Balance += amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:   "Deposit",
		Amount: amount,
	})
}

func (b *BankAccount) Withdraw(amount float64) {
	if amount <= 0 {
		fmt.Println("Invalid withdraw amount")
		return
	}

	if amount > b.Balance {
		fmt.Println("Insufficient funds")
		return
	}

	b.Balance -= amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:   "Withdraw",
		Amount: amount,
	})
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
func (b *BankAccount) PrintTransactions() {
	fmt.Println("Transactions:")
	for _, t := range b.Transactions {
		fmt.Printf("- %s: %.2f\n", t.Type, t.Amount)
	}
}
