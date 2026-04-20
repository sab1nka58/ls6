package installment

import "fmt"

func ExampleMonthlyPayment() {
	p := Product{
		ID:     1,
		Name:   "Xiaomi Redmi Note 14 6/128 ГБ",
		Price:  2499000,
		Months: 12,
	}

	fmt.Println(MonthlyPayment(p))

	// Output:
	// 208250
}
