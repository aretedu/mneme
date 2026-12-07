package domain

import (
	"fmt"
	"slices"
)

type Algorithm string

const (
	AlgorithmAuto    Algorithm = "auto"
	AlgorithmSM2     Algorithm = "sm2"
	AlgorithmFSRS    Algorithm = "fsrs"
	AlgorithmLeitner Algorithm = "leitner"
)

var Algorithms = []Algorithm{AlgorithmSM2, AlgorithmFSRS, AlgorithmLeitner}

const (
	MaxRetireAfter   = 20
	MinRetention     = 0.7
	MaxRetention     = 0.97
	DefaultRetention = 0.9
)

type Settings struct {
	Algorithm   Algorithm
	RetireAfter int
	Retention   float64
}

func ParseAlgorithm(raw string) (Algorithm, error) {
	a := Algorithm(raw)
	if a == AlgorithmAuto || slices.Contains(Algorithms, a) {
		return a, nil
	}

	return "", &ValidationError{Message: "algorithm must be one of auto, sm2, fsrs, leitner"}
}

func (s Settings) Validate() error {
	if _, err := ParseAlgorithm(string(s.Algorithm)); err != nil {
		return err
	}

	if s.RetireAfter < 0 || s.RetireAfter > MaxRetireAfter {
		return &ValidationError{Message: fmt.Sprintf("retire after must be between 0 and %d", MaxRetireAfter)}
	}

	if s.Retention < MinRetention || s.Retention > MaxRetention {
		return &ValidationError{
			Message: fmt.Sprintf("retention must be between %.2f and %.2f", MinRetention, MaxRetention),
		}
	}

	return nil
}

func (s Settings) Resolve(fallback Algorithm) Settings {
	if s.Algorithm == AlgorithmAuto || s.Algorithm == "" {
		s.Algorithm = fallback
	}

	return s
}

func (s Settings) Scheduler() Scheduler {
	switch s.Algorithm {
	case AlgorithmSM2:
		return SM2{}
	case AlgorithmLeitner:
		return Leitner{}
	default:
		return NewFSRS(s.Retention)
	}
}
