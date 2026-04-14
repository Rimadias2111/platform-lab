package arena

import (
	"arena"
	"math/rand"
)

const PayloadSize = 1024

type Data struct {
	ID      int
	Payload [PayloadSize]byte
}

func Run(n int) {
	mem := arena.NewArena()
	defer mem.Free()

	for i := 0; i < n; i++ {
		d := arena.New[Data](mem)
		d.ID = i
		// Simulate some work
		_, _ = rand.Read(d.Payload[:])
		_ = d.ID
	}
}
