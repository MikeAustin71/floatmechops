package floatmech

import (
	"sync"
	"sync/atomic"
)

// nextOrderedFloatMechMutexID generates globally unique, non-zero
// lock-ordering identifiers for orderedFloatMechMutex instances.
var nextOrderedFloatMechMutexID atomic.Uint64

// orderedFloatMechMutex wraps a sync.Mutex together with an
// immutable, lazily-initialized unique ID so multiple mutexes can
// always be acquired in a globally consistent order without relying
// on memory addresses or reflection.
type orderedFloatMechMutex struct {
	mu sync.Mutex
	id atomic.Uint64
}

// Lock acquires the underlying sync.Mutex and engages a lock.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (om *orderedFloatMechMutex) Lock() {
	om.mu.Lock()
}

// Unlock releases the underlying sync.Mutex lock.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (om *orderedFloatMechMutex) Unlock() {
	om.mu.Unlock()
}

// lockID returns the permanent, unique, non-zero lock-ordering
// identifier for this orderedFloatMechMutex.  Zero-initialized
// instances are atomically assigned an ID on first call.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// uint64
// The returned uint64 contains the ID encapsulated in the
// orderedFloatMechMutex instance.
func (om *orderedFloatMechMutex) lockID() uint64 {

	if id := om.id.Load(); id != 0 {
		return id
	}

	newID := nextOrderedFloatMechMutexID.Add(1)

	// If om.id = 0 - assign om.id the new value of 'newID'
	if om.id.CompareAndSwap(0, newID) {
		return newID
	}

	return om.id.Load()
}
