package cgo

/*
#include <stdlib.h>
*/
import "C"
import (
	"math/rand"
	"unsafe"
)

const PayloadSize = 1024

type Data struct {
	ID      int
	Payload [PayloadSize]byte
}

func Run(n int) {
	size := C.size_t(unsafe.Sizeof(Data{}))
	for i := 0; i < n; i++ {
		ptr := C.malloc(size)
		if ptr == nil {
			panic("C.malloc failed")
		}
		
		d := (*Data)(ptr)
		d.ID = i
		
		// Simulate some work
		// We can slice the C memory for rand.Read
		// But be careful with pointers. 
		// d.Payload is an array, d.Payload[:] works but refers to C memory?
		// Yes, Go can read/write to C memory.
		_, _ = rand.Read(d.Payload[:])
		_ = d.ID
		
		C.free(ptr)
	}
}
