package main

import (
	"fmt"
	"os"
	"time"

	"github.com/mateothegreat/go-test-scenario-generator-k6/conf"
	"github.com/spf13/cobra" // [12, 13, 14]
	"gopkg.in/yaml.v3"       // [15, 16, 17, 18, 19, 20, 21, 6, 22, 23, 24]
)

var (
	numScenarios    int
	minDurationStr  string
	maxDurationStr  string
	avgLoad         int
	loadVariance    int
	rampDurationStr string
	timeUnit        string
	preAllocatedVUs int
	maxVUs          int
	outputFile      string
	seed            int64
	useSeed         bool // To check if the seed flag was actually provided
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "k6-scenario-gen",
	Short: "Generates randomized k6 scenario configurations for load testing.",
	Long: `k6-scenario-gen is a CLI tool that creates k6 scenario configurations
in YAML format. It introduces randomness into test duration and load (RPS)
to simulate more realistic user traffic patterns based on provided ranges
and averages.

The output YAML contains a 'scenarios' block compatible with the k6
'ramping-arrival-rate' executor structure.`,
	// RunE is used instead of Run to handle errors returned by the execution logic [3, 25]
	RunE: func(cmd *cobra.Command, args []string) error {
		// Validate and parse durations
		minDuration, err := time.ParseDuration(minDurationStr)
		if err != nil {
			return fmt.Errorf("invalid minimum duration format: %w. Use format like '1m', '30s', '1h30m'", err)
		}
		maxDuration, err := time.ParseDuration(maxDurationStr)
		if err != nil {
			return fmt.Errorf("invalid maximum duration format: %w. Use format like '1m', '30s', '1h30m'", err)
		}
		rampDuration, err := time.ParseDuration(rampDurationStr)
		if err != nil {
			return fmt.Errorf("invalid ramp duration format: %w. Use format like '1m', '30s', '1h30m'", err)
		}

		// Prepare generation configuration
		config := conf.GenerationConfig{
			NumScenarios:    numScenarios,
			MinDuration:     minDuration,
			MaxDuration:     maxDuration,
			AvgLoad:         avgLoad,
			LoadVariance:    loadVariance,
			RampDuration:    rampDuration,
			TimeUnit:        timeUnit,
			PreAllocatedVUs: preAllocatedVUs,
			MaxVUs:          maxVUs,
			OutputFile:      outputFile,
		}

		// Handle optional seed
		if useSeed {
			config.Seed = &seed // [3]
		}

		// Generate scenarios
		generatedScenarios, err := GenerateScenarios(config)
		if err != nil {
			return fmt.Errorf("error generating scenarios: %w", err)
		}

		// Prepare the final YAML structure
		outputConfig := conf.Config{
			Scenarios: generatedScenarios,
		}

		// Marshal to YAML [15, 16, 17, 18, 19]
		yamlData, err := yaml.Marshal(&outputConfig)
		if err != nil {
			return fmt.Errorf("error marshalling scenarios to YAML: %w", err)
		}

		// Write YAML to file [15, 19, 23]
		err = os.WriteFile(outputFile, yamlData, 0644)
		if err != nil {
			return fmt.Errorf("error writing YAML to file '%s': %w", outputFile, err)
		}

		fmt.Printf("Successfully generated %d scenarios to %s\n", numScenarios, outputFile)
		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Define flags using Cobra's PersistentFlags for global flags or Flags for local ones [26, 3, 25]
	rootCmd.Flags().IntVarP(&numScenarios, "num-scenarios", "n", 1, "Number of distinct scenario configurations to generate")
	rootCmd.Flags().StringVar(&minDurationStr, "min-duration", "", "Minimum duration for the steady-state stage (e.g., '1m', '30s') (required)")
	rootCmd.Flags().StringVar(&maxDurationStr, "max-duration", "", "Maximum duration for the steady-state stage (e.g., '10m', '2h') (required)")
	rootCmd.Flags().IntVar(&avgLoad, "avg-load", 0, "Target average load (iterations per timeUnit) for the steady-state stage (required)")
	rootCmd.Flags().IntVar(&loadVariance, "load-variance", 0, "Percentage variance around avg-load (0-100, e.g., 20 for +/- 20%)")
	rootCmd.Flags().StringVar(&rampDurationStr, "ramp-duration", "30s", "Duration for ramp-up and ramp-down stages (e.g., '15s', '1m')")
	rootCmd.Flags().StringVarP(&timeUnit, "time-unit", "u", "1s", "Time unit for arrival rates (e.g., '1s', '1m')")
	rootCmd.Flags().IntVar(&preAllocatedVUs, "pre-allocated-vus", 50, "k6 scenario option: Initial VU pool size")
	rootCmd.Flags().IntVar(&maxVUs, "max-vus", 200, "k6 scenario option: Maximum VUs allowed")
	rootCmd.Flags().StringVarP(&outputFile, "output-file", "o", "k6-config.yaml", "Path to write the generated YAML configuration")
	rootCmd.Flags().Int64Var(&seed, "seed", 0, "Optional seed for pseudo-random number generator (for deterministic output)")
	rootCmd.Flags().BoolVar(&useSeed, "use-seed", false, "Explicitly use the value provided by --seed (even if 0)") // Hidden helper flag

	// Mark required flags [3]
	rootCmd.MarkFlagRequired("min-duration")
	rootCmd.MarkFlagRequired("max-duration")
	rootCmd.MarkFlagRequired("avg-load")

	// Associate the --use-seed flag with the --seed flag implicitly
	// This allows us to know if the user *intended* to provide a seed, even if it's 0.
	// We hide --use-seed as it's an internal detail.
	rootCmd.Flags().Lookup("use-seed").Hidden = true
	rootCmd.Flags().Lookup("seed").NoOptDefVal = "0" // Allows --seed without value to mean seed=0
	// When --seed is used (even without a value), set useSeed to true
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("seed") {
			useSeed = true
		}
		return nil
	}
}
