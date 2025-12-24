package standard

import (
	"math/rand"
)

const PayloadSize = 1024

type Data struct {
	ID      int
	Payload [PayloadSize]byte
}

func Run(n int) {
	for i := 0; i < n; i++ {
		d := &Data{
			ID: i,
		}
		// Simulate some work
		_, _ = rand.Read(d.Payload[:])
		_ = d.ID
	}
}
