package util

import (
	"math"
)

func SecondsToHours(seconds int) float64 {
	return math.Round(float64(seconds)/360) / 10
}

func SecondsToMinutes(seconds int) float64 {
	return math.Round(float64(seconds)/6) / 10
}

func MetersToKilometers(meters float64) float64 {
	return math.Round(meters/100) / 10
}
