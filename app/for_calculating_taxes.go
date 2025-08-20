package app

import "bsene/tax-calculator/ports/driven"

func CalculateTax(repository driven.ForGettingTaxes, amount int) float64 {
	return repository.TaxRate(amount) * float64(amount)
}
