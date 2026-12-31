package util

import (
	"math"
)

func MetersToKilometers(meters float64) float64 {
	return math.Ceil(meters/100) / 10
}

func SecondsToMinutes(seconds int) int {
	return int(math.Ceil(float64(seconds) / 60))
}

func SecondsToHours(seconds int) float64 {
	return math.Round(float64(seconds)/360) / 10
}
