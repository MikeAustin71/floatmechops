package floatmech

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// 3. Hammers the exact AB-BA scenario on freshly zero-valued mutexes
// so lazy ID creation and opposing lock orders collide every iteration.
//
// RUN THIS TEST FROM CLI:
// go test -race -count=10 -timeout=30s
func TestOrderedMutex_FreshPairABBA(t *testing.T) {
	const iterations = 5000

	done := make(chan struct{})
	failCh := make(chan error, 1)

	reportFailure := func(err error) {
		select {
		case failCh <- err:
		default:
		}
	}

	go func() {
		defer close(done)

		for i := 0; i < iterations; i++ {
			var a, b orderedFloatMechMutex
			var sharedA, sharedB int

			start := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(2)

			go func() {
				defer wg.Done()
				<-start

				lockOps := new(lockOpsFloatMechMutex)
				if err := lockOps.lockOrderedFloatMechMutexPair(&a, &b); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 1 lock error: %w", i, err))
					return
				}

				sharedA++
				sharedB++

				if err := lockOps.unlockOrderedFloatMechMutexPair(&a, &b); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 1 unlock error: %w", i, err))
					return
				}
			}()

			go func() {
				defer wg.Done()
				<-start

				lockOps := new(lockOpsFloatMechMutex)
				if err := lockOps.lockOrderedFloatMechMutexPair(&b, &a); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 2 lock error: %w", i, err))
					return
				}

				sharedA++
				sharedB++

				if err := lockOps.unlockOrderedFloatMechMutexPair(&b, &a); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 2 unlock error: %w", i, err))
					return
				}
			}()

			close(start)
			wg.Wait()

			select {
			case err := <-failCh:
				reportFailure(err)
				return
			default:
			}

			if sharedA != 2 || sharedB != 2 {
				reportFailure(fmt.Errorf("iteration %d: expected (2, 2), got (%d, %d)", i, sharedA, sharedB))
				return
			}
		}
	}()

	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()

	select {
	case <-done:
	case <-timer.C:
		t.Fatal("timed out during AB-BA stress test (possible deadlock)")
	}

	select {
	case err := <-failCh:
		t.Fatal(err)
	default:
	}
}
