package driving

import (
	"testing"

	"bsene/tax-calculator/adapters/driven"
	"bsene/tax-calculator/app"
	"github.com/stretchr/testify/assert"
)

func TestShouldCalculate20PercentTaxAmount(t *testing.T) {

	twentyPercentRate := &driven.FixedTaxRate{Rate: 0.2}

	assert.Equal(t, 20.0, app.CalculateTax(twentyPercentRate, 100))
	assert.Equal(t, 4.0, app.CalculateTax(twentyPercentRate, 20))
	assert.Equal(t, 405.0, app.CalculateTax(twentyPercentRate, 2025))

}

func TestShouldCalculate60PercentTaxAmount(t *testing.T) {

	sixtyPercentRate := &driven.FixedTaxRate{Rate: 0.6}
	assert.Equal(t, 60.0, app.CalculateTax(sixtyPercentRate, 100))
	assert.Equal(t, 12.0, app.CalculateTax(sixtyPercentRate, 20))
	assert.Equal(t, 1215.0, app.CalculateTax(sixtyPercentRate, 2025))
}
