package main

import (
	"testing"
	"time"

	"github.com/mateothegreat/go-test-scenario-generator-k6/conf"
	"github.com/stretchr/testify/assert" // [7, 11]
	"github.com/stretchr/testify/require"
)

func TestGenerateScenarios_CorrectNumber(t *testing.T) {
	config := conf.GenerationConfig{
		NumScenarios:    5,
		MinDuration:     1 * time.Minute,
		MaxDuration:     2 * time.Minute,
		AvgLoad:         100,
		LoadVariance:    10,
		RampDuration:    10 * time.Second,
		TimeUnit:        "1s",
		PreAllocatedVUs: 10,
		MaxVUs:          50,
	}
	scenarios, err := GenerateScenarios(config)
	require.NoError(t, err)
	assert.Len(t, scenarios, 5, "Should generate the correct number of scenarios")
}

func TestGenerateScenarios_ParameterRanges(t *testing.T) {
	minDur := 30 * time.Second
	maxDur := 90 * time.Second
	avgLoad := 50
	variance := 20 // 50 +/- 20% => 40 to 60
	minLoad := 40
	maxLoad := 60
	rampDur := 5 * time.Second

	config := conf.GenerationConfig{
		NumScenarios:    10, // Generate multiple to increase chance of hitting boundaries
		MinDuration:     minDur,
		MaxDuration:     maxDur,
		AvgLoad:         avgLoad,
		LoadVariance:    variance,
		RampDuration:    rampDur,
		TimeUnit:        "1s",
		PreAllocatedVUs: 20,
		MaxVUs:          100,
	}

	scenarios, err := GenerateScenarios(config)
	require.NoError(t, err)
	require.NotEmpty(t, scenarios)

	for name, s := range scenarios {
		// Check Executor and base params
		assert.Equal(t, "ramping-arrival-rate", s.Executor, "Scenario %s: Executor should be ramping-arrival-rate", name)
		assert.Equal(t, config.TimeUnit, s.TimeUnit, "Scenario %s: TimeUnit should match config", name)
		assert.Equal(t, config.PreAllocatedVUs, s.PreAllocatedVUs, "Scenario %s: PreAllocatedVUs should match config", name)
		assert.Equal(t, config.MaxVUs, s.MaxVUs, "Scenario %s: MaxVUs should match config", name)
		require.NotNil(t, s.StartRate, "Scenario %s: StartRate should not be nil", name)
		assert.Equal(t, 0, *s.StartRate, "Scenario %s: StartRate should be 0", name)

		// Check Stages structure
		require.Len(t, s.Stages, 3, "Scenario %s: Should have exactly 3 stages", name)

		rampDurStr := rampDur.String()
		// Stage 1 (Ramp-up)
		assert.Equal(t, rampDurStr, s.Stages[0].Duration, "Scenario %s: Stage 1 duration should match ramp duration", name)
		assert.GreaterOrEqual(t, s.Stages[0].Target, minLoad, "Scenario %s: Stage 1 target load should be within range (min)", name)
		assert.LessOrEqual(t, s.Stages[0].Target, maxLoad, "Scenario %s: Stage 1 target load should be within range (max)", name)

		// Stage 2 (Steady State)
		steadyDuration, err := time.ParseDuration(s.Stages[1].Duration)
		require.NoError(t, err, "Scenario %s: Stage 2 duration should be parsable", name)
		assert.GreaterOrEqual(t, steadyDuration, minDur, "Scenario %s: Stage 2 duration should be within range (min)", name)
		assert.LessOrEqual(t, steadyDuration, maxDur, "Scenario %s: Stage 2 duration should be within range (max)", name)
		assert.Equal(t, s.Stages[0].Target, s.Stages[1].Target, "Scenario %s: Stage 1 and 2 target load should be equal", name) // Target load is the same for ramp-up and steady

		// Stage 3 (Ramp-down)
		assert.Equal(t, rampDurStr, s.Stages[2].Duration, "Scenario %s: Stage 3 duration should match ramp duration", name)
		assert.Equal(t, 0, s.Stages[2].Target, "Scenario %s: Stage 3 target load should be 0", name)
	}
}

func TestGenerateScenarios_DeterministicOutputWithSeed(t *testing.T) {
	seed := int64(12345) // Fixed seed [3, 4]
	config1 := conf.GenerationConfig{
		NumScenarios:    2,
		MinDuration:     1 * time.Minute,
		MaxDuration:     1 * time.Minute, // Fixed duration
		AvgLoad:         100,
		LoadVariance:    0, // Fixed load
		RampDuration:    15 * time.Second,
		TimeUnit:        "1s",
		PreAllocatedVUs: 10,
		MaxVUs:          50,
		Seed:            &seed,
	}
	config2 := conf.GenerationConfig{ // Same config, same seed
		NumScenarios:    2,
		MinDuration:     1 * time.Minute,
		MaxDuration:     1 * time.Minute,
		AvgLoad:         100,
		LoadVariance:    0,
		RampDuration:    15 * time.Second,
		TimeUnit:        "1s",
		PreAllocatedVUs: 10,
		MaxVUs:          50,
		Seed:            &seed,
	}

	scenarios1, err1 := GenerateScenarios(config1)
	require.NoError(t, err1)

	scenarios2, err2 := GenerateScenarios(config2)
	require.NoError(t, err2)

	// Check that both generations produced identical results
	assert.Equal(t, scenarios1, scenarios2, "Generating with the same seed should produce identical scenarios")

	// Check specific values for the known seed (these might change if rand algorithm changes, but should be consistent)
	require.Contains(t, scenarios1, "scenario_1")
	assert.Equal(t, "1m0s", scenarios1["scenario_1"].Stages[1].Duration) // Duration is fixed in config
	assert.Equal(t, 100, scenarios1["scenario_1"].Stages[1].Target)      // Load is fixed in config
	assert.Equal(t, "15s", scenarios1["scenario_1"].Stages[2].Duration)

	require.Contains(t, scenarios1, "scenario_2")
	assert.Equal(t, "1m0s", scenarios1["scenario_2"].Stages[1].Duration)
	assert.Equal(t, 100, scenarios1["scenario_2"].Stages[1].Target)
	assert.Equal(t, "15s", scenarios1["scenario_2"].Stages[2].Duration)
}

func TestGenerateScenarios_EdgeCases(t *testing.T) {
	// Test case 1: MinDuration == MaxDuration
	seed := int64(987)
	config1 := conf.GenerationConfig{
		NumScenarios:    1,
		MinDuration:     45 * time.Second,
		MaxDuration:     45 * time.Second,
		AvgLoad:         10,
		LoadVariance:    0,
		RampDuration:    5 * time.Second,
		TimeUnit:        "1m",
		PreAllocatedVUs: 5,
		MaxVUs:          10,
		Seed:            &seed,
	}
	scenarios1, err1 := GenerateScenarios(config1)
	require.NoError(t, err1)
	require.Len(t, scenarios1, 1)
	assert.Equal(t, "45s", scenarios1["scenario_1"].Stages[1].Duration, "Duration should be fixed when min=max")
	assert.Equal(t, 10, scenarios1["scenario_1"].Stages[1].Target, "Load should be fixed when variance=0")
	assert.Equal(t, "5s", scenarios1["scenario_1"].Stages[2].Duration)
	assert.Equal(t, "1m", scenarios1["scenario_1"].TimeUnit)

	// Test case 2: AvgLoad = 0
	config2 := conf.GenerationConfig{
		NumScenarios:    1,
		MinDuration:     10 * time.Second,
		MaxDuration:     20 * time.Second,
		AvgLoad:         0,
		LoadVariance:    50, // Variance on 0 is still 0
		RampDuration:    2 * time.Second,
		TimeUnit:        "1s",
		PreAllocatedVUs: 1,
		MaxVUs:          5,
		Seed:            &seed,
	}
	scenarios2, err2 := GenerateScenarios(config2)
	require.NoError(t, err2)
	require.Len(t, scenarios2, 1)
	assert.Equal(t, 0, scenarios2["scenario_1"].Stages[1].Target, "Target load should be 0 when avgLoad=0")
	assert.Equal(t, 0, scenarios2["scenario_1"].Stages[2].Target, "Target load should be 0 when avgLoad=0")
	// assert.Equal(t, "2s", scenarios2["scenario_1"].Stages[1].Duration)
	// assert.Equal(t, "2s", scenarios2["scenario_1"].Stages[2].Duration)
	// Check duration is still randomized correctly
	steadyDur, _ := time.ParseDuration(scenarios2["scenario_1"].Stages[1].Duration)
	assert.GreaterOrEqual(t, steadyDur, 10*time.Second)
	assert.LessOrEqual(t, steadyDur, 20*time.Second)
}

func TestGenerateScenarios_InputValidationErrors(t *testing.T) {
	// Error: MinDuration > MaxDuration
	configErrDur := conf.GenerationConfig{
		NumScenarios: 1,
		MinDuration:  2 * time.Minute,
		MaxDuration:  1 * time.Minute, // Invalid
		AvgLoad:      100,
		LoadVariance: 10,
		RampDuration: 10 * time.Second,
	}
	_, errDur := GenerateScenarios(configErrDur)
	assert.Error(t, errDur)
	assert.Contains(t, errDur.Error(), "minimum duration")

	// Error: Invalid LoadVariance
	configErrVar := conf.GenerationConfig{
		NumScenarios: 1,
		MinDuration:  1 * time.Minute,
		MaxDuration:  2 * time.Minute,
		AvgLoad:      100,
		LoadVariance: 110, // Invalid
		RampDuration: 10 * time.Second,
	}
	_, errVar := GenerateScenarios(configErrVar)
	assert.Error(t, errVar)
	assert.Contains(t, errVar.Error(), "load variance")

	// Error: Negative AvgLoad
	configErrLoad := conf.GenerationConfig{
		NumScenarios: 1,
		MinDuration:  1 * time.Minute,
		MaxDuration:  2 * time.Minute,
		AvgLoad:      -50, // Invalid
		LoadVariance: 10,
		RampDuration: 10 * time.Second,
	}
	_, errLoad := GenerateScenarios(configErrLoad)
	assert.Error(t, errLoad)
	assert.Contains(t, errLoad.Error(), "average load must be non-negative")
}
