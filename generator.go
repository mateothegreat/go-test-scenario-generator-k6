package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/mateothegreat/go-test-scenario-generator-k6/conf"
)

// GenerateScenarios creates a map of k6 scenario configurations based on the provided config.
func GenerateScenarios(cfg conf.GenerationConfig) (map[string]conf.Scenario, error) {
	scenarios := make(map[string]conf.Scenario)

	// Initialize random number generator source
	var r *rand.Rand
	if cfg.Seed != nil {
		// Use provided seed for deterministic output [3, 4]
		r = rand.New(rand.NewSource(*cfg.Seed))
	} else {
		// Use time-based seed for variability [3]
		r = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	// Validate duration range
	if cfg.MinDuration > cfg.MaxDuration {
		return nil, fmt.Errorf("minimum duration (%s) cannot be greater than maximum duration (%s)", cfg.MinDuration, cfg.MaxDuration)
	}

	// Validate load variance
	if cfg.LoadVariance < 0 || cfg.LoadVariance > 100 {
		return nil, fmt.Errorf("load variance must be between 0 and 100, got %d", cfg.LoadVariance)
	}

	// Validate average load
	if cfg.AvgLoad < 0 {
		return nil, fmt.Errorf("average load must be non-negative, got %d", cfg.AvgLoad)
	}

	rampDurationStr := cfg.RampDuration.String() // Format ramp duration once

	for i := 1; i <= cfg.NumScenarios; i++ {
		scenarioName := fmt.Sprintf("scenario_%d", i)

		// 1. Randomize Load [5, 6]
		minLoad := cfg.AvgLoad * (100 - cfg.LoadVariance) / 100
		maxLoad := cfg.AvgLoad * (100 + cfg.LoadVariance) / 100
		if minLoad < 0 {
			minLoad = 0 // Ensure load is not negative
		}
		targetLoad := 0
		if maxLoad >= minLoad { // Avoid panic if maxLoad < minLoad (e.g., avgLoad=0)
			targetLoad = r.Intn(maxLoad-minLoad+1) + minLoad
		}

		// 2. Randomize Duration [5, 6]
		minDurationSec := int64(cfg.MinDuration.Seconds())
		maxDurationSec := int64(cfg.MaxDuration.Seconds())
		randomDurationSec := minDurationSec
		if maxDurationSec > minDurationSec {
			randomDurationSec = r.Int63n(maxDurationSec-minDurationSec+1) + minDurationSec
		}
		mainDuration := time.Duration(randomDurationSec) * time.Second
		mainDurationStr := mainDuration.String() // Format to k6 compatible string (e.g., "1m30s")

		// 3. Generate Stages [7, 8]
		stages := []conf.Stage{
			{ // Ramp-up
				Duration: rampDurationStr,
				Target:   targetLoad,
			},
			{ // Steady State
				Duration: mainDurationStr,
				Target:   targetLoad,
			},
			{ // Ramp-down
				Duration: rampDurationStr,
				Target:   0,
			},
		}

		// 4. Assemble Scenario [8, 9]
		startRate := 0 // Default start rate for ramping-arrival-rate
		scenario := conf.Scenario{
			Executor:        "ramping-arrival-rate", // [10, 8]
			TimeUnit:        cfg.TimeUnit,           // [8, 9]
			PreAllocatedVUs: cfg.PreAllocatedVUs,    // [8, 9]
			MaxVUs:          cfg.MaxVUs,             // [8, 9]
			Stages:          stages,                 // [7, 8]
			StartRate:       &startRate,             // [8]
			// GracefulStop: "30s", // Can be added as a flag later
		}

		// 5. Store Scenario
		scenarios[scenarioName] = scenario
	}

	return scenarios, nil
}
