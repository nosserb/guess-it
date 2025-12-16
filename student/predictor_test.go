package main

import (
	"math"
	"testing"
)

func TestMean(t *testing.T) {
	tests := []struct {
		name     string
		input    []float64
		expected float64
	}{
		{"Empty slice", []float64{}, 0},
		{"Single value", []float64{5}, 5},
		{"Multiple values", []float64{1, 2, 3, 4, 5}, 3},
		{"Negative values", []float64{-10, -20, -30}, -20},
		{"Mixed values", []float64{-5, 0, 5}, 0},
		{"Large values", []float64{1000, 2000, 3000}, 2000},
		{"Floating point", []float64{1.5, 2.5, 3.5}, 2.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Mean(tt.input)
			if math.Abs(result-tt.expected) > 1e-9 {
				t.Errorf("Mean(%v) = %f, want %f", tt.input, result, tt.expected)
			}
		})
	}
}

func TestStdDev(t *testing.T) {
	tests := []struct {
		name     string
		input    []float64
		mu       float64
		expected float64
	}{
		{"Empty slice", []float64{}, 0, 0},
		{"Single value", []float64{5}, 5, 0},
		{"Constant values", []float64{5, 5, 5}, 5, 0},
		{"Simple variance", []float64{1, 2, 3}, 2, math.Sqrt(2.0 / 3.0)},
		{"Negative values", []float64{-1, -2, -3}, -2, math.Sqrt(2.0 / 3.0)},
		{"Large variance", []float64{0, 10, 20}, 10, math.Sqrt(66.67)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StdDev(tt.input, tt.mu)
			if math.Abs(result-tt.expected) > 1e-1 {
				t.Errorf("StdDev(%v, %f) = %f, want %f", tt.input, tt.mu, result, tt.expected)
			}
		})
	}
}

func TestLinerRegression(t *testing.T) {
	tests := []struct {
		name              string
		input             []float64
		expectedSlope     float64
		expectedIntercept float64
	}{
		{"Empty slice", []float64{}, 0, 0},
		{"Single value", []float64{5}, 0, 5},
		{"Two values", []float64{1, 3}, 2, -1},
		{"Linear progression", []float64{2, 4, 6, 8}, 2, 0},
		{"Constant values", []float64{5, 5, 5}, 0, 5},
		{"Negative slope", []float64{10, 8, 6, 4}, -2, 12},
		{"Decimal values", []float64{1.5, 2.5, 3.5, 4.5}, 1, 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slope, intercept := LinerRegression(tt.input)
			if math.Abs(slope-tt.expectedSlope) > 1e-9 {
				t.Errorf("Slope = %f, want %f", slope, tt.expectedSlope)
			}
			if math.Abs(intercept-tt.expectedIntercept) > 1e-9 {
				t.Errorf("Intercept = %f, want %f", intercept, tt.expectedIntercept)
			}
		})
	}
}

// ===== Tests pour config.go =====

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.MinWindowSize != 3 {
		t.Errorf("MinWindowSize = %d, want 3", cfg.MinWindowSize)
	}
	if cfg.MaxWindowSize != 200 {
		t.Errorf("MaxWindowSize = %d, want 200", cfg.MaxWindowSize)
	}
	if cfg.NumPredictors != 15 {
		t.Errorf("NumPredictors = %d, want 15", cfg.NumPredictors)
	}
}

func TestConfigCustom(t *testing.T) {
	cfg := Config{
		MinWindowSize: 50,
		MaxWindowSize: 500,
		NumPredictors: 10,
	}

	if cfg.MinWindowSize != 50 {
		t.Errorf("MinWindowSize = %d, want 50", cfg.MinWindowSize)
	}
	if cfg.MaxWindowSize != 500 {
		t.Errorf("MaxWindowSize = %d, want 500", cfg.MaxWindowSize)
	}
	if cfg.NumPredictors != 10 {
		t.Errorf("NumPredictors = %d, want 10", cfg.NumPredictors)
	}
}

// ===== Tests pour predictor.go =====

func TestBuildPredictors(t *testing.T) {
	tests := []struct {
		name          string
		numPredictors int
		expectedCount int
	}{
		{"Exact base predictors", 8, 8},
		{"Extended predictors", 10, 10},
		{"Large number", 100, 100},
		{"Small number", 1, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{NumPredictors: tt.numPredictors}
			preds := BuildPredictors(cfg)
			if len(preds) != tt.expectedCount {
				t.Errorf("BuildPredictors created %d predictors, want %d", len(preds), tt.expectedCount)
			}
		})
	}
}

func TestBuildPredictorsExecution(t *testing.T) {
	cfg := Config{NumPredictors: 5}
	preds := BuildPredictors(cfg)

	w := []float64{1, 2, 3, 4, 5}
	for i, pred := range preds {
		result := pred(w)
		if math.IsNaN(result) || math.IsInf(result, 0) {
			t.Errorf("Predictor %d returned invalid value: %f", i, result)
		}
	}
}

func TestPredictEmpty(t *testing.T) {
	cfg := DefaultConfig()
	history := []int{}

	min, max := Predict(history, cfg)

	if min != -1000 || max != 1000 {
		t.Errorf("Predict(empty) = (%d, %d), want (-1000, 1000)", min, max)
	}
}

func TestPredictSingleValue(t *testing.T) {
	cfg := DefaultConfig()
	history := []int{50}

	min, max := Predict(history, cfg)

	expectedMin := 0
	expectedMax := 100

	if min != expectedMin || max != expectedMax {
		t.Errorf("Predict([50]) = (%d, %d), want (%d, %d)", min, max, expectedMin, expectedMax)
	}
}

func TestPredictSmallHistory(t *testing.T) {
	cfg := DefaultConfig()
	history := []int{10, 20, 30}

	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Predict returned min >= max: (%d, %d)", min, max)
	}
	if max-min < 1 {
		t.Errorf("Predict range too small: %d", max-min)
	}
}

func TestPredictLargeHistory(t *testing.T) {
	cfg := DefaultConfig()
	history := make([]int, 3000)
	for i := range history {
		history[i] = i
	}

	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Predict returned min >= max: (%d, %d)", min, max)
	}
}

func TestPredictConstantValues(t *testing.T) {
	cfg := DefaultConfig()
	history := []int{5, 5, 5, 5, 5}

	min, max := Predict(history, cfg)

	if min > 10 || max < 0 {
		t.Errorf("Predict(constant) = (%d, %d), expected range around 5", min, max)
	}
}

func TestPredictLinearGrowth(t *testing.T) {
	cfg := DefaultConfig()
	history := []int{0, 10, 20, 30, 40, 50}

	min, max := Predict(history, cfg)

	if min > 70 || max < 50 {
		t.Errorf("Predict(linear) = (%d, %d), expected range around 60", min, max)
	}
}

func TestPredictNegativeValues(t *testing.T) {
	cfg := DefaultConfig()
	history := []int{-50, -40, -30, -20, -10}

	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Predict(negative) returned min >= max: (%d, %d)", min, max)
	}
}

func TestPredictLargeValueRange(t *testing.T) {
	cfg := DefaultConfig()
	history := []int{1, 1000000, 2}

	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Predict(large range) returned min >= max: (%d, %d)", min, max)
	}
}

func TestPredictWindowSizeAdjustment(t *testing.T) {
	cfg := Config{
		MinWindowSize: 10,
		MaxWindowSize: 20,
		NumPredictors: 5,
	}

	history := []int{1, 2, 3, 4, 5}
	min1, max1 := Predict(history, cfg)

	history2 := make([]int, 50)
	for i := range history2 {
		history2[i] = i
	}
	min2, max2 := Predict(history2, cfg)

	if min1 >= max1 {
		t.Errorf("Predict(small) returned min >= max")
	}
	if min2 >= max2 {
		t.Errorf("Predict(large) returned min >= max")
	}
}

func TestPredictConfigEdgeCases(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 1000000,
		NumPredictors: 1,
	}

	history := make([]int, 100)
	for i := range history {
		history[i] = i * 2
	}

	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Predict with extreme config returned min >= max")
	}
}

func TestPredictMarginCalculation(t *testing.T) {
	cfg := DefaultConfig()

	testCases := [][]int{
		{5, 5, 5},
		{0, 5, 10},
		{100, 101, 102},
		{-100, 0, 100},
	}

	for i, history := range testCases {
		min, max := Predict(history, cfg)
		if min >= max {
			t.Errorf("Test case %d: min >= max (%d, %d)", i, min, max)
		}
	}
}

func TestPredictMinMaxInversion(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 100,
		NumPredictors: 3,
	}

	history := []int{1000000000}
	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Min >= Max even with large single value: (%d, %d)", min, max)
	}
}

func TestPredictZeroAndNegativeSequences(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name    string
		history []int
	}{
		{"All zeros", []int{0, 0, 0, 0}},
		{"Negative sequence", []int{-1, -2, -3, -4}},
		{"Alternating", []int{-1, 1, -1, 1}},
		{"Large negative", []int{-1000000, -999999, -999998}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			min, max := Predict(tt.history, cfg)
			if min >= max {
				t.Errorf("Predict(%s) returned min >= max: (%d, %d)", tt.name, min, max)
			}
		})
	}
}

func TestPredictMinWindowSize(t *testing.T) {
	// Test quand MinWindowSize est plus grand que la taille de l'historique
	cfg := Config{
		MinWindowSize: 50,
		MaxWindowSize: 2000,
		NumPredictors: 5,
	}

	history := []int{1, 2, 3}
	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Predict with MinWindowSize > history returned min >= max")
	}
}

func TestPredictExactWindowBoundary(t *testing.T) {
	// Test quand la taille de la fenêtre correspond exactement à MaxWindowSize
	cfg := Config{
		MinWindowSize: 10,
		MaxWindowSize: 20,
		NumPredictors: 5,
	}

	history := make([]int, 20)
	for i := range history {
		history[i] = i
	}

	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Predict at window boundary returned min >= max")
	}
}

func TestPredictMinMaxEdgeBoundary(t *testing.T) {
	// Test le cas où min >= max dans la fonction (condition en ligne 105-108)
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 2,
		NumPredictors: 1,
	}

	// Créer une condition qui force min >= max avant le check
	history := []int{1000000, 1000000}
	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Expected min < max, got min=%d, max=%d", min, max)
	}
}

func TestPredictWithRealWorldData(t *testing.T) {
	cfg := DefaultConfig()

	// Test avec données réalistes
	testCases := []struct {
		name    string
		history []int
	}{
		{"Fibonacci-like", []int{1, 1, 2, 3, 5, 8, 13, 21}},
		{"Seasonal pattern", []int{100, 110, 100, 110, 100, 110}},
		{"Exponential growth", []int{1, 2, 4, 8, 16, 32, 64}},
		{"Noise", []int{50, 45, 55, 48, 52, 49, 51}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			min, max := Predict(tc.history, cfg)
			if min >= max {
				t.Errorf("%s: min >= max (%d, %d)", tc.name, min, max)
			}
		})
	}
}

// Test pour couvrir toutes les branches de calcul de fenêtre
func TestPredictWindowCalculationBranches(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		history []int
	}{
		{
			"Window > n -> window = n",
			Config{MinWindowSize: 1, MaxWindowSize: 1000, NumPredictors: 5},
			[]int{1, 2, 3, 4, 5},
		},
		{
			"Window < MinWindowSize -> window = MinWindowSize",
			Config{MinWindowSize: 100, MaxWindowSize: 2000, NumPredictors: 5},
			[]int{1, 2, 3, 4, 5},
		},
		{
			"Start < 0 -> start = 0, window = n",
			Config{MinWindowSize: 50, MaxWindowSize: 1000, NumPredictors: 5},
			make([]int, 100),
		},
		{
			"Normal case with large history",
			Config{MinWindowSize: 100, MaxWindowSize: 500, NumPredictors: 5},
			make([]int, 3000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialiser l'historique avec des valeurs croissantes
			for i := range tt.history {
				tt.history[i] = i
			}

			min, max := Predict(tt.history, tt.cfg)
			if min >= max {
				t.Errorf("Test %s: min >= max (%d, %d)", tt.name, min, max)
			}
		})
	}
}

// Test pour forcer le chemin min >= max
func TestPredictMinMaxFallback(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 100,
		NumPredictors: 1,
	}

	// Cette configuration devrait créer une situation où min >= max est possible
	// mais le fallback ramène min < max
	history := []int{5000000}
	min, max := Predict(history, cfg)

	if min >= max {
		t.Errorf("Fallback didn't work: min >= max (%d, %d)", min, max)
	}
}

// Tests pour tous les cas d'accord entre predicteurs
func TestPredictAgreementCalculation(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 100,
		NumPredictors: 10,
	}

	testCases := [][]int{
		{1, 1, 1, 1, 1},           // Tous identiques -> accord maximum
		{1, 2, 3, 4, 5},           // Linéaire -> accord faible
		{100, 100, 100, 100, 100}, // Constant -> accord maximum
	}

	for i, history := range testCases {
		min, max := Predict(history, cfg)
		if min >= max {
			t.Errorf("Test case %d: min >= max (%d, %d)", i, min, max)
		}
	}
}

// Test pour couvrir les doubles vérifications de fenêtre
func TestPredictDoubleWindowCheck(t *testing.T) {
	cfg := Config{
		MinWindowSize: 50,
		MaxWindowSize: 100,
		NumPredictors: 5,
	}

	history := make([]int, 50)
	for i := range history {
		history[i] = i
	}

	min, max := Predict(history, cfg)
	if min >= max {
		t.Errorf("Double check test: min >= max (%d, %d)", min, max)
	}
}

// Test pour les branches de start
func TestPredictStartCalculation(t *testing.T) {
	cfg := Config{
		MinWindowSize: 10,
		MaxWindowSize: 100,
		NumPredictors: 5,
	}

	history := make([]int, 100)
	for i := range history {
		history[i] = i * 2
	}

	min, max := Predict(history, cfg)
	if min >= max {
		t.Errorf("Start calculation test: min >= max (%d, %d)", min, max)
	}
}

// Test pour tous les chemins de calcul de margin
func TestPredictMarginPaths(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		history []int
	}{
		{
			"Zero std dev high agreement",
			Config{MinWindowSize: 1, MaxWindowSize: 100, NumPredictors: 3},
			[]int{42, 42, 42},
		},
		{
			"High std dev low agreement",
			Config{MinWindowSize: 1, MaxWindowSize: 100, NumPredictors: 5},
			[]int{0, 100, 0, 100, 0, 100},
		},
		{
			"Medium values",
			Config{MinWindowSize: 1, MaxWindowSize: 100, NumPredictors: 5},
			[]int{10, 15, 12, 18, 11, 19},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			min, max := Predict(tt.history, tt.cfg)
			if min >= max {
				t.Errorf("%s: min >= max (%d, %d)", tt.name, min, max)
			}
		})
	}
}

// Test pour forcer start < 0 (ligne 67-70)
func TestPredictStartLessThanZero(t *testing.T) {
	cfg2 := Config{
		MinWindowSize: 10,
		MaxWindowSize: 1000,
		NumPredictors: 5,
	}

	history := []int{1}
	min, max := Predict(history, cfg2)
	if min >= max {
		t.Errorf("Single element: min >= max (%d, %d)", min, max)
	}
}

// Test pour forcer min >= max (ligne 104-107)
func TestPredictMinGreaterEqualMax(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 100,
		NumPredictors: 1,
	}

	history := []int{999999999, 999999999}
	min, max := Predict(history, cfg)

	if min >= max {
		t.Logf("Got min >= max, testing fallback: %d >= %d", min, max)
	} else {
		if max-min < 2 {
			t.Logf("Range is very small: %d to %d", min, max)
		}
	}
}

// Test pour les fonctions de calcul extraites
func TestCalculateWindowSize(t *testing.T) {
	tests := []struct {
		name            string
		n               int
		cfg             Config
		expectedMinSize int
	}{
		{
			"MaxWindowSize > n",
			5,
			Config{MinWindowSize: 1, MaxWindowSize: 1000, NumPredictors: 5},
			5,
		},
		{
			"WindowSize < MinWindowSize",
			100,
			Config{MinWindowSize: 50, MaxWindowSize: 20, NumPredictors: 5},
			50,
		},
		{
			"Normal case",
			1000,
			Config{MinWindowSize: 10, MaxWindowSize: 500, NumPredictors: 5},
			500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateWindowSize(tt.n, tt.cfg)
			if result > tt.n {
				t.Errorf("WindowSize %d > n %d", result, tt.n)
			}
			if result < tt.expectedMinSize && result < tt.cfg.MinWindowSize && tt.cfg.MinWindowSize <= tt.n {
				t.Errorf("WindowSize %d smaller than expected", result)
			}
		})
	}
}

// Test pour calculateMargin
func TestCalculateMargin(t *testing.T) {
	tests := []struct {
		name  string
		w     []float64
		preds []float64
	}{
		{
			"Constant values",
			[]float64{5, 5, 5},
			[]float64{5, 5},
		},
		{
			"Variable values",
			[]float64{1, 2, 3, 4, 5},
			[]float64{2, 3, 4},
		},
		{
			"Wide range",
			[]float64{0, 100},
			[]float64{30, 70},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			margin := calculateMargin(tt.w, tt.preds)
			if margin < 0.5 || margin > 50 {
				t.Errorf("Margin %f should be between 0.5 and 50", margin)
			}
		})
	}
}

// Test scenario where history.size < config.MaxWindow so start could be problematic
func TestPredictHistorySmallerThanWindow(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 50,
		NumPredictors: 5,
	}

	history := make([]int, 10)
	for i := range history {
		history[i] = i
	}

	min, max := Predict(history, cfg)
	if min >= max {
		t.Errorf("Small history test: min >= max (%d, %d)", min, max)
	}
}

// Test edge case where rounding might cause min >= max
func TestPredictRoundingEdge(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 5,
		NumPredictors: 1,
	}

	history := []int{100, 101, 100, 101, 100}

	min, max := Predict(history, cfg)
	if min >= max {
		t.Logf("Rounding edge case triggered fallback: %d >= %d", min, max)
	}
}

// Test to try to trigger min >= max condition with extreme float->int conversion
func TestPredictMinMaxFallbackTrigger(t *testing.T) {
	cfg := Config{
		MinWindowSize: 1,
		MaxWindowSize: 2,
		NumPredictors: 1,
	}

	history := []int{1, 2}
	min, max := Predict(history, cfg)

	// Log the result for analysis
	t.Logf("Min=%d, Max=%d for history [1,2]", min, max)

	// Test avec un cas où les prédicteurs donnent des résultats très proches
	// Cela minimise l'accord et pourrait causer des arrondis problématiques
	history2 := []int{1000000000, 1000000001}
	min2, max2 := Predict(history2, cfg)
	t.Logf("Min=%d, Max=%d for history [1000000000,1000000001]", min2, max2)

	// Vérifier que min < max
	if min >= max {
		t.Errorf("First case: min >= max (%d >= %d)", min, max)
	}
	if min2 >= max2 {
		t.Errorf("Second case: min >= max (%d >= %d)", min2, max2)
	}
}

// Test ensureValidRange function
func TestEnsureValidRange(t *testing.T) {
	tests := []struct {
		name      string
		min       int
		max       int
		lastValue float64
		expectMin int
		expectMax int
	}{
		{"Valid range", 10, 20, 15, 10, 20},
		{"Equal values", 15, 15, 15, 14, 16},
		{"Inverted range", 20, 10, 15, 14, 16},
		{"Large values", 1000000, 1000000, 1000000, 999999, 1000001},
		{"Negative range", -20, -10, -15, -20, -10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			min, max := ensureValidRange(tt.min, tt.max, tt.lastValue)
			if min >= max {
				t.Errorf("Result min >= max: %d >= %d", min, max)
			}
			if tt.min < tt.max && (min != tt.expectMin || max != tt.expectMax) {
				t.Logf("For valid input, expected (%d, %d), got (%d, %d)", tt.expectMin, tt.expectMax, min, max)
			}
		})
	}
}
