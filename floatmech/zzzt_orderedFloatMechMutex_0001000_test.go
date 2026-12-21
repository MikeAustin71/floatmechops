package floatmech

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

// 1. Verifies lazy lockID() assignment is race-free, non-zero,
// immutable per instance, and globally unique across instances.
func TestOrderedMutex_LockIDConcurrentInit(t *testing.T) {
	const (
		numObjects = 100
		numCallers = 16 // 1,600 goroutines (well under -race's 8,128 live goroutine limit)
	)

	mutexes := make([]orderedFloatMechMutex, numObjects)
	results := make([][]uint64, numObjects)
	for i := range results {
		results[i] = make([]uint64, numCallers)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup

	for o := 0; o < numObjects; o++ {
		for c := 0; c < numCallers; c++ {
			wg.Add(1)
			go func(objIdx, callerIdx int) {
				defer wg.Done()
				<-start
				results[objIdx][callerIdx] = mutexes[objIdx].lockID()
			}(o, c)
		}
	}

	close(start)
	wg.Wait()

	seen := make(map[uint64]struct{}, numObjects)
	for o := 0; o < numObjects; o++ {
		first := results[o][0]
		if first == 0 {
			t.Fatalf("object %d received zero lockID", o)
		}
		for c := 1; c < numCallers; c++ {
			if results[o][c] != first {
				t.Fatalf("object %d lockID mismatch: got %d and %d", o, first, results[o][c])
			}
		}
		if _, exists := seen[first]; exists {
			t.Fatalf("duplicate lockID %d assigned across distinct objects", first)
		}
		seen[first] = struct{}{}
	}
}

// 2. Multi-goroutine random pair transfers from a small pool.
// Catches N-way lock cycles, i==j self-deadlocks, unlock bugs, and data races.
func TestOrderedMutex_PairPoolNoDeadlockOrRace(t *testing.T) {
	const (
		numMutexes    = 6
		numWorkers    = 12
		itersPerWork  = 3000
		initialAmount = 1000
	)

	mutexes := make([]orderedFloatMechMutex, numMutexes)
	balances := make([]int64, numMutexes)
	for i := range balances {
		balances[i] = initialAmount
	}
	expectedTotal := int64(numMutexes * initialAmount)

	start := make(chan struct{})
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(workerID + 1)))
			<-start

			for iter := 0; iter < itersPerWork; iter++ {
				i := rng.Intn(numMutexes)
				j := rng.Intn(numMutexes)

				var err error

				lockOps := new(lockOpsFloatMechMutex)

				err = lockOps.lockOrderedFloatMechMutexPair(&mutexes[i], &mutexes[j])

				if err != nil {
					fmt.Printf("error in lockOrderedFloatMechMutexPair: %s\n", err)
					return
				}

				if i != j {
					balances[i]--
					balances[j]++
				} else {
					// Mutate under single-lock path so -race verifies lock is held
					balances[i]++
					balances[i]--
				}
				err = lockOps.unlockOrderedFloatMechMutexPair(&mutexes[i], &mutexes[j])
				if err != nil {
					fmt.Printf("error in unlockOrderedFloatMechMutexPair: %s\n", err)
					return
				}
			}
		}(w)
	}

	close(start)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()

	select {
	case <-done:
	case <-timer.C:
		t.Fatal("timed out waiting for pool workers (possible deadlock)")
	}

	// Also verifies every mutex was properly unlocked by re-acquiring each one.
	var actualTotal int64
	for i := range mutexes {
		mutexes[i].Lock()
		actualTotal += balances[i]
		mutexes[i].Unlock()
	}

	if actualTotal != expectedTotal {
		t.Fatalf("conservation invariant violated: expected %d, got %d", expectedTotal, actualTotal)
	}
}
