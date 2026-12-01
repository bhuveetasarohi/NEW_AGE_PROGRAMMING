package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

func (b *Book) ApplyDiscount(percent float64) {
	b.Price -= (b.Price * percent / 100)
}

func main() {
	b1 := Book{"A", 100, 13}
	b2 := Book{"B", 200, 12}

	fmt.Println("Book 1:", b1.TotalValue())
	fmt.Println("Book 2:", b2.TotalValue())

	b1.ApplyDiscount(10)

	fmt.Println("Book 1 new price:", b1.Price)
	fmt.Println("New total:", b1.TotalValue())
}
