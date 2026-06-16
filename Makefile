.PHONY: bench

bench:
	GOEXPERIMENT=arenas go run ./memory-experiments/cmd/bench