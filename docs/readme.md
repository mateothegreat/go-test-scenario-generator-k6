# K6 Scenario Generator

Generating Dynamic k6 Load Testing Scenarios with Randomized Profiles

The primary goal of this tool is to automate the generation of dynamic k6 load testing scenarios. It introduces controlled randomness into key parameters – specifically test duration and target load (Requests Per Second, RPS) – to better mimic the variability observed in real user traffic.6 The tool accepts user-defined ranges and averages for these parameters and generates multiple distinct k6 scenario configurations.

The output is formatted as a YAML file, providing a structured representation of the k6 scenarios configuration block. While k6 primarily consumes configuration via JavaScript options 3, the generated YAML serves as a clear, human-readable definition that can be integrated into k6 test setups, potentially through pre-processing or by manually incorporating the structure into the k6 JavaScript options object. The target consumer for this YAML output is ultimately the k6 load testing tool

## TL;DR


```shell
 go run . \
     --num-scenarios 5 \
     --avg-load 100 \
     --load-variance 20 \
     --min-duration 2m \
     --max-duration 5m \
     --output-file k6-scenarios-default.yaml
```

## Understanding k6 Scenarios and Load Profiles

k6 offers flexibility in configuring load tests. Test parameters, such as the number of Virtual Users (VUs), test duration, iteration count, and load profiles, can be set through several mechanisms: command-line flags, environment variables, directly within the JavaScript test script's options object, or via configuration files (typically JavaScript) Embedding options directly within the script using export let options = {... }; is common practice for simplicity and repeatability.

A core concept in k6 for defining complex load patterns is Scenarios. Scenarios allow for fine-grained control over VU allocation, iteration patterns, and execution schedules. Multiple scenarios can run concurrently or sequentially within a single test script, each potentially executing different JavaScript functions or targeting different parts of an application
  
### k6 Scenario Executors

Each scenario utilizes an executor to define how VUs and iterations behave over time. k6 provides several executor types catering to different testing models:

#### VU-based Executors

- shared-iterations: A fixed total number of iterations is distributed among available VUs.
- per-vu-iterations: Each VU executes a specific number of iterations.
- constant-vus: A fixed number of VUs run iterations continuously for a specified duration.
- ramping-vus: The number of VUs changes over time according to defined stages.

#### Arrival-Rate Executors (Open Model)

- constant-arrival-rate: Maintains a constant rate of new iterations per time unit.
- ramping-arrival-rate: The rate of new iterations changes over time according to defined stages.

#### Other Executors

- externally-controlled: Allows manual control over VUs and iterations during the test run.

For simulating varying levels of request throughput (load average/RPS) as requested by the user, the ramping-arrival-rate executor is the most suitable choice.

It directly controls the iteration start rate over time via stages, allowing simulation of fluctuating traffic patterns. Arrival-rate executors require careful configuration of preAllocatedVUs and maxVUs to ensure enough VUs are available to meet the target rate, preventing dropped_iterations.

### k6 Stages

Executors like ramping-vus and ramping-arrival-rate use stages to define how the load (either VUs or iteration rate) changes over the test duration.

Stages are defined as an array within the scenario's options, where each stage object specifies a duration and a target (target VUs or target iterations per timeUnit).

A common and realistic load profile involves three distinct phases, easily modeled with stages:

- Ramp-up: Gradually increase the load from zero (or a low baseline) to the desired target level.
- Steady State: Maintain the target load for a specific duration, simulating peak traffic or normal operating conditions.
- Ramp-down: Gradually decrease the load back to zero, simulating the end of a peak period.

The randomization logic in k6-scenario-gen will focus on generating this 3-stage profile for the ramping-arrival-rate executor.

Randomness will be applied primarily to the duration and target rate of the steady-state (middle) stage, while using configurable, potentially shorter, durations for the ramp-up and ramp-down stages.

## Usage

### Arguments

The following arguments can be used to customize the generated k6 scenarios:

| Argument              | Default          | Description                                                                                                                 |
| --------------------- | ---------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `--num-scenarios`     | 1                | Number of distinct scenario configurations to generate.                                                                     |
| `--min-duration`      | Required         | Minimum duration for the steady-state stage (e.g., "1m", "30s").                                                            |
| `--max-duration`      | Required         | Maximum duration for the steady-state stage (e.g., "10m", "2h").                                                            |
| `--avg-load`          | Required         | The target average load (iterations per timeUnit) for the steady-state stage.                                               |
| `--load-variance`     | 0                | Percentage variance around --avg-load (e.g., 20 means load can be avg-load +/- 20%). Allows for randomized load targets.    |
| `--ramp-duration`     | "30s"            | Duration used for both the ramp-up and ramp-down stages. Provides a consistent ramping profile.                             |
| `--time-unit`         | "1s"             | The time unit for arrival rates (startRate and stage target) in k6.                                                         |
| `--pre-allocated-vus` | 50               | Default value for k6's preAllocatedVUs scenario option.                                                                     |
| `--max-vus`           | 200              | Default value for k6's maxVUs scenario option.                                                                              |
| `--output-file`       | "k6-config.yaml" | Path where the generated YAML configuration will be written.                                                                |
| `--seed`              | Optional         | A seed value for the pseudo-random number generator. If provided, generation becomes deterministic, aiding reproducibility. |

## Command-Line Parameters

The following parameters can be used to customize the generated k6 scenarios:

```shell
 go run . \
     --num-scenarios 5 \
     --avg-load 100 \
     --load-variance 20 \
     --min-duration 2m \
     --max-duration 5m \
     --output-file k6-scenarios-default.yaml
```
