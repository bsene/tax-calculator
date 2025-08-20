package driven

type ForGettingTaxes interface {
	TaxRate(amount int) float64
}
