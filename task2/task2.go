package main

import "fmt"

type Money int

const (
	MaxBooks         = 3
	FinePerDay Money = 100
)

func (m Money) String() string {
	n := int(m)
	sign := ""

	if n < 0 {
		sign = "-"
		n = -n
	}

	if n < 1000 {
		return fmt.Sprintf("%s%d KZT", sign, n)
	}

	result := fmt.Sprintf("%03d", n%1000)
	n /= 1000

	for n >= 1000 {
		result = fmt.Sprintf("%03d %s", n%1000, result)
		n /= 1000
	}

	return fmt.Sprintf("%s%d %s KZT", sign, n, result)
}

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return fmt.Errorf("%s has unpaid fines", a.Name)
	}

	for _, book := range a.Borrowed {
		if book == id {
			return fmt.Errorf("book %d is already borrowed", id)
		}
	}

	if len(a.Borrowed) >= MaxBooks {
		return fmt.Errorf("%s has reached the limit of 3 books", a.Name)
	}

	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	for i, book := range a.Borrowed {
		if book == id {
			a.Borrowed = append(a.Borrowed[:i], a.Borrowed[i+1:]...)
			a.Fines += Money(daysLate) * FinePerDay
			return nil
		}
	}

	return fmt.Errorf("%s has not borrowed book %d", a.Name, id)
}

func (a *Account) Pay(amount Money) Money {
	if amount >= a.Fines {
		change := amount - a.Fines
		a.Fines = 0
		return change
	}

	a.Fines -= amount
	return 0
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %s",
		a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func main() {
	fmt.Println(Money(1250000), "|", Money(-500),
		"|", Money(0), "|", Money(999))

	a := Account{Name: "Aruzhan"}

	for _, id := range []int{101, 205, 101, 310, 412} {
		if err := a.Borrow(id); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println(a)

	if err := a.Return(205, 4); err != nil {
		fmt.Println("error:", err)
	}

	if err := a.Return(999, 0); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println(a)

	if err := a.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}

	change := a.Pay(300)
	fmt.Println("paid 300 KZT, change:", change)

	change = a.Pay(1000)
	fmt.Println("paid 1 000 KZT, change:", change)

	if err := a.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println(a)
}
