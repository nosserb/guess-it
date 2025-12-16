package main

type Config struct {
	MinWindowSize int
	MaxWindowSize int
	NumPredictors int
}

func DefaultConfig() Config {
	return Config{
		MinWindowSize: 3,
		MaxWindowSize: 50,
		NumPredictors: 8,
	}
}
