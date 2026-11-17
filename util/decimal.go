package util

import (
	"github.com/shopspring/decimal"
)

func DecimalAdd(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	result := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		result = result.Add(decimal.NewFromFloat(arg))
	}

	return result.InexactFloat64()
}

func DecimalSub(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	result := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		result = result.Sub(decimal.NewFromFloat(arg))
	}

	return result.InexactFloat64()
}

func DecimalMul(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	result := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		result = result.Mul(decimal.NewFromFloat(arg))
	}

	return result.InexactFloat64()
}

func DecimalDiv(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	result := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		result = result.Div(decimal.NewFromFloat(arg))
	}

	return result.InexactFloat64()
}
