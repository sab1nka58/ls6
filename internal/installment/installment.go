package installment

import "fmt"

type ProductID int
type Price int
type Months int

type Product struct {
	ID     ProductID
	Name   string
	Price  Price
	Months Months
}

func MonthlyPayment(p Product) int {
	return int(p.Price) / int(p.Months)
}

func EarlyExit(p Product) string {
	if p.Months < 3 || p.Months > 24 {
		//fmt.Println("Неверный срок рассрочки min 3 max 24")
		return "Неверный срок рассрочки min 3 max 24 mecяцев"
	}
	return fmt.Sprintf(
		"Рассрочка: %d месяцев\nВ месяц: %d сум",
		p.Months,
		MonthlyPayment(p),
	)
}

func PrintProduct(p Product) {
	fmt.Println("Товар:", p.Name)
	fmt.Println("Цена:", p.Price, "сум")
	fmt.Println(EarlyExit(p))

}
