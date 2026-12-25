package util

import (
	"github.com/shopspring/decimal"
)

func DecimalAdd(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	value := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		value = value.Add(decimal.NewFromFloat(arg))
	}

	return value.InexactFloat64()
}

func DecimalSub(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	value := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		value = value.Sub(decimal.NewFromFloat(arg))
	}

	return value.InexactFloat64()
}

func DecimalMul(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	value := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		value = value.Mul(decimal.NewFromFloat(arg))
	}

	return value.InexactFloat64()
}

func DecimalDiv(args ...float64) float64 {
	if len(args) == 0 {
		return 0
	}

	value := decimal.NewFromFloat(args[0])
	for _, arg := range args[1:] {
		value = value.Div(decimal.NewFromFloat(arg))
	}

	return value.InexactFloat64()
}

func DecimalRound(value float64, places int32) float64 {
	return decimal.NewFromFloat(value).Round(places).InexactFloat64()
}
