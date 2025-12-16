package main

import "math"

func Mean(x []float64) float64 {
	if len(x) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range x {
		s += v
	}
	return s / float64(len(x))
}

func StdDev(x []float64, mu float64) float64 {
	if len(x) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range x {
		d := v - mu
		sum += d * d
	}
	return math.Sqrt(sum / float64(len(x)))
}

func LinerRegression(x []float64) (slope, intercept float64) {
	n := float64(len(x))
	if n == 0 {
		return 0, 0
	}
	sumX, sumY, sumXY, sumXX := 0.0, 0.0, 0.0, 0.0
	for i, yi := range x {
		xi := float64(i + 1)
		sumX += xi
		sumY += yi
		sumXY += xi * yi
		sumXX += xi * xi
	}
	den := n*sumXX - sumX*sumX
	if math.Abs(den) < 1e-9 {
		return 0, sumY / n
	}
	slope = (n*sumXY - sumX*sumY) / den
	intercept = (sumY - slope*sumX) / n
	return slope, intercept
}
