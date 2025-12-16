package main

import (
	"math"
)

type PredictorFunc func([]float64) float64

var basePredictors = []PredictorFunc{

	func(w []float64) float64 { return Mean(w) },

	func(w []float64) float64 {
		slope, intercept := LinerRegression(w)
		return slope*float64(len(w)+1) + intercept
	},

	func(w []float64) float64 {
		return w[len(w)-1]
	},

	func(w []float64) float64 {
		sum := 0.0
		weights := 0.0
		for i := 0; i < len(w); i++ {
			weight := float64(i + 1)
			sum += w[i] * weight
			weights += weight
		}
		return sum / weights
	},

		
	func(w []float64) float64 {
		if len(w) < 2 {
			return w[len(w)-1]
		}
		return w[len(w)-1] + (w[len(w)-1] - w[len(w)-2])
	},

	func(w []float64) float64 {
		if len(w) < 3 {
			return w[len(w)-1]
		}
		return (w[len(w)-1] + w[len(w)-2] + w[len(w)-3]) / 3.0
	},

	func(w []float64) float64 {
		alpha := 0.3
		s := w[0]
		for i := 1; i < len(w); i++ {
			s = alpha*w[i] + (1-alpha)*s
		}
		return s
	},

	func(w []float64) float64 {
		if len(w) < 2 {
			return w[len(w)-1]
		}
		start := len(w) / 2
		sum := 0.0
		for i := start; i < len(w); i++ {
			sum += w[i]
		}
		return sum / float64(len(w)-start)
	},
}

func BuildPredictors(cfg Config) []PredictorFunc {
	preds := make([]PredictorFunc, len(basePredictors))
	copy(preds, basePredictors)

	for len(preds) < cfg.NumPredictors {
		base := preds[len(preds)%len(basePredictors)]
		idx := len(preds)

		preds = append(preds, func(w []float64) float64 {
			return base(w) * (1 + 0.01*float64(idx))
		})
	}

	return preds
}

func Predict(history []int, cfg Config) (int, int) {
	n := len(history)

	if n == 0 {
		return -200, 200
	}
	if n == 1 {
		v := history[0]
		return v - 100, v + 100
	}

	windowSize := n
	if windowSize > cfg.MaxWindowSize {
		windowSize = cfg.MaxWindowSize
	}
	if windowSize < cfg.MinWindowSize {
		windowSize = cfg.MinWindowSize
	}

	start := n - windowSize
	if start < 0 {
		start = 0
		windowSize = n
	}

	w := make([]float64, windowSize)
	for i := range w {
		w[i] = float64(history[start+i])
	}

	predictors := BuildPredictors(cfg)
	preds := make([]float64, len(predictors))
	for i, p := range predictors {
		preds[i] = p(w)
	}

	finalPred := Mean(preds)

	margin := calculateAggressiveMargin(w, preds)

	min := int(math.Floor(finalPred - margin))
	max := int(math.Ceil(finalPred + margin))

	if min >= max {
		min = int(finalPred) - 50
		max = int(finalPred) + 50
	}

	return min, max
}

func calculateAggressiveMargin(w []float64, preds []float64) float64 {
	meanW := Mean(w)
	stdW := StdDev(w, meanW)

	minVal, maxVal := w[0], w[0]
	for _, v := range w {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	dataRange := maxVal - minVal

	minPred, maxPred := preds[0], preds[0]
	for _, p := range preds {
		if p < minPred {
			minPred = p
		}
		if p > maxPred {
			maxPred = p
		}
	}
	predRange := maxPred - minPred

	maxDiff := 0.0
	if len(w) >= 2 {
		for i := 1; i < len(w); i++ {
			diff := math.Abs(w[i] - w[i-1])
			if diff > maxDiff {
				maxDiff = diff
			}
		}
	}


	margin1 := stdW * 3.0 
	margin2 := dataRange * 0.4 
	margin3 := predRange * 2.0 
	margin4 := maxDiff * 3.0   

	margin := margin1
	if margin2 > margin {
		margin = margin2
	}
	if margin3 > margin {
		margin = margin3
	}
	if margin4 > margin {
		margin = margin4
	}

	margin += 10.0

	if margin < 20.0 {
		margin = 20.0
	}

	if len(w) < 5 {
		margin *= 2.0
	} else if len(w) < 10 {
		margin *= 1.5
	}

	return margin
}
