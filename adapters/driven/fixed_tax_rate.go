package driven

type FixedTaxRate struct {
	Rate float64
}

func (s *FixedTaxRate) TaxRate(amount int) float64 {
	return s.Rate
}
