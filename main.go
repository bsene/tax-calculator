package main

import (
	"bsene/tax-calculator/adapters/driven"
	"bsene/tax-calculator/app"
	"fmt"
)

func main() {
	taxAdapter := &driven.FixedTaxRate{Rate: 0.2} // 20% tax rate
	result := app.CalculateTax(taxAdapter, 100)
	fmt.Printf("Tax for amount 100: %.2f\n", result)
}
