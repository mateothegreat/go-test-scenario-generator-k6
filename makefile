run:
	go run . \
					--num-scenarios 5 \
					--avg-load 100 \
					--load-variance 20 \
					--min-duration 2m \
					--max-duration 5m \
					--output-file k6-scenarios-default.yaml