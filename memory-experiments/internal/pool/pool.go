package pool

import (
	"math/rand"
	"sync"
)

const PayloadSize = 1024

type Data struct {
	ID      int
	Payload [PayloadSize]byte
}

var dataPool = sync.Pool{
	New: func() any {
		return &Data{}
	},
}

func Run(n int) {
	for i := 0; i < n; i++ {
		d := dataPool.Get().(*Data)
		d.ID = i
		// Simulate some work
		_, _ = rand.Read(d.Payload[:])
		_ = d.ID
		
		// Reset not strictly necessary for simple struct but good practice
		dataPool.Put(d)
	}
}
