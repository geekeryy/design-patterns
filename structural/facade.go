package structural

import "fmt"

func Facade() {
	bank := Bank{}
	user := User{Name: "John"}
	bank.Deposit(user, Money{Amount: 100})
	bank.Withdrawal(user, Money{Amount: 1000})
	bank.Withdrawal(user, Money{Amount: 100})
}

type Bank struct {
	Users []*User
}

func (b *Bank) Deposit(u User, m Money) {
	if m.Check() {
		for _, user := range b.Users {
			if user.Name == u.Name {
				user.Balance.Amount += m.Amount
				fmt.Println("Depositing money")
				return
			}
		}
		u.Balance.Amount += m.Amount
		b.Users = append(b.Users, &u)
		fmt.Println("Depositing money")
	} else {
		fmt.Println("Money is not enough")
	}
}

func (b *Bank) Withdrawal(u User, m Money) {
	if b.CheckBalance(u, m) {
		fmt.Println("Withdrawing money")
	} else {
		fmt.Println("Money is not enough")
	}
}

func (b *Bank) CheckBalance(u User, m Money) bool {
	for _, user := range b.Users {
		if user.Name == u.Name {
			if user.Balance.Amount >= m.Amount {
				user.Balance.Amount -= m.Amount
				return true
			} else {
				return false
			}
		}
	}
	return false
}

type User struct {
	Name    string
	Balance Money
}

type Money struct {
	Amount int
}

func (m *Money) Check() bool {
	return m.Amount > 0
}
