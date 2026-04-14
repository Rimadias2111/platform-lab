package main

import (
	"fmt"
	"time"
	"runtime"

	"platform-lab/memory-experiments/internal/arena"
	"platform-lab/memory-experiments/internal/cgo"
	"platform-lab/memory-experiments/internal/pool"
	"platform-lab/memory-experiments/internal/standard"
)

func main() {
	n := 100_000
	fmt.Printf("Running benchmarks with N=%d\n", n)

	// Standard
	measure("Standard", func() {
		standard.Run(n)
	})

	// Pool
	measure("Sync.Pool", func() {
		pool.Run(n)
	})

	// Arena
	measure("Arena", func() {
		arena.Run(n)
	})

	// CGO
	measure("CGO", func() {
		cgo.Run(n)
	})
}

func measure(name string, f func()) {
	runtime.GC()
	start := time.Now()
	f()
	elapsed := time.Since(start)
	fmt.Printf("[%s] took %v\n", name, elapsed)
}
