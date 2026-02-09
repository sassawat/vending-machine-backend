package services

import (
	"errors"
	"fmt"
)

var (
	ErrInsufficientPayment = errors.New("insufficient payment")
	ErrCannotProvideChange = errors.New("cannot provide exact change")
	ErrInvalidDenomination = errors.New("invalid denomination")
)

type ChangeCalculator interface {
	Calculate(amountPaid, productPrice float64, moneyStocks map[int]int) (ChangeResult, error)
	CalculateTotalAmount(moneyInserted map[int]int) float64
	ValidateDenominations(moneyInserted map[int]int) error
}

type ChangeResult struct {
	TotalChange float64     `json:"total_change"`
	Breakdown   map[int]int `json:"breakdown"`
}

type changeCalculator struct{}

func NewChangeCalculator() ChangeCalculator {
	return &changeCalculator{}
}

func (c *changeCalculator) Calculate(amountPaid, productPrice float64, moneyStocks map[int]int) (ChangeResult, error) {
	change := amountPaid - productPrice

	if change < 0 {
		return ChangeResult{}, ErrInsufficientPayment
	}

	if change == 0 {
		return ChangeResult{
			TotalChange: 0,
			Breakdown:   make(map[int]int),
		}, nil
	}

	denominations := []int{1000, 500, 100, 50, 20, 10, 5, 1}
	breakdown := make(map[int]int)

	// Convert change to satang (cents) to avoid floating point issues
	remainingChange := int((change * 100) + 0.5) // Round to nearest integer

	for _, denom := range denominations {
		if remainingChange <= 0 {
			break
		}

		available := moneyStocks[denom]
		if available <= 0 {
			continue
		}

		needed := remainingChange / (denom * 100) // Convert denomination to satang
		if needed <= 0 {
			continue
		}

		toUse := needed
		if toUse > available {
			toUse = available
		}

		if toUse > 0 {
			breakdown[denom] = toUse
			remainingChange -= toUse * denom * 100
		}
	}

	if remainingChange > 0 {
		return ChangeResult{}, ErrCannotProvideChange
	}

	return ChangeResult{
		TotalChange: change,
		Breakdown:   breakdown,
	}, nil
}

func (c *changeCalculator) CalculateTotalAmount(moneyInserted map[int]int) float64 {
	total := 0.0
	for denom, quantity := range moneyInserted {
		total += float64(denom * quantity)
	}
	return total
}

func (c *changeCalculator) ValidateDenominations(moneyInserted map[int]int) error {
	validDenominations := map[int]bool{
		1:    true,
		5:    true,
		10:   true,
		20:   true,
		50:   true,
		100:  true,
		500:  true,
		1000: true,
	}

	for denom := range moneyInserted {
		if !validDenominations[denom] {
			return fmt.Errorf("invalid denomination: %d", denom)
		}
	}

	return nil
}
