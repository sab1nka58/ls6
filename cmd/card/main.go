package main

import "ls6/internal/installment"

func main() {

	p := installment.Product{
		ID:     7291,
		Name:   "Xiaomi Redmi Note 14",
		Price:  2499000,
		Months: 78,
	}

	installment.PrintProduct(p)

}
