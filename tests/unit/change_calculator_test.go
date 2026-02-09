package unit

import (
	"testing"
	"vending-machine-backend/internal/services"

	"github.com/stretchr/testify/assert"
)

func TestChangeCalculator_Calculate(t *testing.T) {
	calculator := services.NewChangeCalculator()

	tests := []struct {
		name           string
		amountPaid     float64
		productPrice   float64
		moneyStocks    map[int]int
		expectedResult services.ChangeResult
		expectedError  error
	}{
		{
			name:         "Exact payment",
			amountPaid:   100.0,
			productPrice: 100.0,
			moneyStocks:  map[int]int{100: 10, 50: 10, 20: 10, 10: 10, 5: 10, 1: 10},
			expectedResult: services.ChangeResult{
				TotalChange: 0.0,
				Breakdown:   map[int]int{},
			},
			expectedError: nil,
		},
		{
			name:         "Change with multiple denominations",
			amountPaid:   150.0,
			productPrice: 100.0,
			moneyStocks:  map[int]int{100: 10, 50: 10, 20: 10, 10: 10, 5: 10, 1: 10},
			expectedResult: services.ChangeResult{
				TotalChange: 50.0,
				Breakdown:   map[int]int{50: 1},
			},
			expectedError: nil,
		},
		{
			name:         "Change with multiple denominations",
			amountPaid:   200.0,
			productPrice: 155.0,
			moneyStocks:  map[int]int{100: 10, 50: 10, 20: 10, 10: 10, 5: 10, 1: 10},
			expectedResult: services.ChangeResult{
				TotalChange: 45.0,
				Breakdown:   map[int]int{20: 2, 5: 1},
			},
			expectedError: nil,
		},
		{
			name:           "Insufficient payment",
			amountPaid:     50.0,
			productPrice:   100.0,
			moneyStocks:    map[int]int{100: 10, 50: 10},
			expectedResult: services.ChangeResult{},
			expectedError:  services.ErrInsufficientPayment,
		},
		{
			name:           "Cannot provide exact change",
			amountPaid:     110.0,
			productPrice:   100.0,
			moneyStocks:    map[int]int{100: 10, 50: 10, 20: 10, 10: 0, 5: 0, 1: 0},
			expectedResult: services.ChangeResult{},
			expectedError:  services.ErrCannotProvideChange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calculator.Calculate(tt.amountPaid, tt.productPrice, tt.moneyStocks)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
			} else {
				assert.NoError(t, err)
			}

			assert.Equal(t, tt.expectedResult.TotalChange, result.TotalChange)
			assert.Equal(t, tt.expectedResult.Breakdown, result.Breakdown)
		})
	}
}

func TestChangeCalculator_CalculateTotalAmount(t *testing.T) {
	calculator := services.NewChangeCalculator()

	tests := []struct {
		name           string
		moneyInserted  map[int]int
		expectedAmount float64
	}{
		{
			name:           "Single denomination",
			moneyInserted:  map[int]int{100: 2},
			expectedAmount: 200.0,
		},
		{
			name:           "Multiple denominations",
			moneyInserted:  map[int]int{100: 1, 50: 1, 20: 1, 10: 1},
			expectedAmount: 180.0,
		},
		{
			name:           "Empty money",
			moneyInserted:  map[int]int{},
			expectedAmount: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount := calculator.CalculateTotalAmount(tt.moneyInserted)
			assert.Equal(t, tt.expectedAmount, amount)
		})
	}
}

func TestChangeCalculator_ValidateDenominations(t *testing.T) {
	calculator := services.NewChangeCalculator()

	tests := []struct {
		name          string
		moneyInserted map[int]int
		expectedError error
	}{
		{
			name:          "Valid denominations",
			moneyInserted: map[int]int{1: 5, 5: 2, 10: 1, 20: 1, 50: 1, 100: 1, 500: 1, 1000: 1},
			expectedError: nil,
		},
		{
			name:          "Invalid denomination",
			moneyInserted: map[int]int{2: 1, 3: 1},
			expectedError: assert.AnError,
		},
		{
			name:          "Mixed valid and invalid",
			moneyInserted: map[int]int{10: 1, 15: 1},
			expectedError: assert.AnError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := calculator.ValidateDenominations(tt.moneyInserted)

			if tt.expectedError != nil {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
