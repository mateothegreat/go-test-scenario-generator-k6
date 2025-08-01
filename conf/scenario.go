package conf

import "time"

// Stage defines a single stage within a k6 scenario's load profile.
type Stage struct {
	Duration string `yaml:"duration"` // Duration string (e.g., "30s", "5m")
	Target   int    `yaml:"target"`   // Target iteration rate for this stage
}

// Scenario defines the configuration for a single k6 scenario.
// Tailored for the 'ramping-arrival-rate' executor.
type Scenario struct {
	Executor        string            `yaml:"executor"`                  // e.g., "ramping-arrival-rate"
	StartTime       string            `yaml:"startTime,omitempty"`       // Optional: Delay scenario start
	GracefulStop    string            `yaml:"gracefulStop,omitempty"`    // Optional: Time to finish iterations (default "30s")
	Exec            string            `yaml:"exec,omitempty"`            // Optional: JS function to execute (default "default")
	Env             map[string]string `yaml:"env,omitempty"`             // Optional: Environment variables for the scenario
	Tags            map[string]string `yaml:"tags,omitempty"`            // Optional: Tags for metrics emitted by this scenario
	Stages          []Stage           `yaml:"stages"`                    // Defines the load progression
	StartRate       *int              `yaml:"startRate,omitempty"`       // Initial iterations per timeUnit (pointer for optional 0)
	TimeUnit        string            `yaml:"timeUnit,omitempty"`        // Time unit for rates (e.g., "1s")
	PreAllocatedVUs int               `yaml:"preAllocatedVUs,omitempty"` // Initial VU pool size
	MaxVUs          int               `yaml:"maxVUs,omitempty"`          // Maximum VUs allowed
}

// K6Config represents the top-level structure of the generated YAML file,
// primarily containing the scenarios map.
type Config struct {
	Scenarios map[string]Scenario `yaml:"scenarios"`
	// Future: Could include other top-level k6 options like 'thresholds', 'summaryTrendStats', etc.
}

// GenerationConfig holds the parsed and validated configuration values from CLI flags,
// used as input for the scenario generation logic.
type GenerationConfig struct {
	NumScenarios    int
	MinDuration     time.Duration
	MaxDuration     time.Duration
	AvgLoad         int
	LoadVariance    int // Percentage
	RampDuration    time.Duration
	TimeUnit        string
	PreAllocatedVUs int
	MaxVUs          int
	OutputFile      string
	Seed            *int64 // Pointer to allow for optional seeding
}
