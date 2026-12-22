package floatmech

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

// TestLeadingNumericSignType_PairPoolNoDeadlockOrRace
//
// Integration stress test using a shared pool of
// LeadingNumericSignType objects.
//
// Multiple goroutines randomly execute pair-lock and single-lock
// operations against the same objects.
//
// Test objectives:
//
//  1. Detect AB-BA and N-way deadlocks.
//  2. Verify self-copy operations do not deadlock.
//  3. Detect concurrent data races with go test -race.
//  4. Exercise concurrent valid/invalid state transitions.
//  5. Verify all workers complete within the timeout.
//  6. Verify all pool mutexes remain accessible.
//  7. Verify final sign-state consistency.
//
// RUN FROM CLI:
//
// go test -race -run '^TestLeadingNumericSignType_PairPoolNoDeadlockOrRace$' -count=10 -timeout=60s
func TestLeadingNumericSignType_PairPoolNoDeadlockOrRace(t *testing.T) {

	const (
		numObjects   = 10
		numWorkers   = 12
		itersPerWork = 3000
		numMethods   = 15
	)

	// -------------------------------------------------------
	// Initialize shared object pool.
	// -------------------------------------------------------

	pool := make([]*LeadingNumericSignType, numObjects)

	for i := range pool {

		pool[i] = new(LeadingNumericSignType).NewLeadingNumericSignType()

		if pool[i] == nil {
			t.Fatalf(
				"pool initialization failed at index %d",
				i)
		}

		if !pool[i].IsValidNoError() {
			t.Fatalf(
				"pool[%d] failed initial validation",
				i)
		}
	}

	// ---------------------------------------------------------
	// Synchronization and error reporting.
	// ---------------------------------------------------------

	start := make(chan struct{})

	var wg sync.WaitGroup

	failCh := make(chan error, 1)

	reportFailure := func(err error) {

		if err == nil {
			return
		}

		select {
		case failCh <- err:
		default:
		}
	}

	// ---------------------------------------------------------
	// Launch concurrent workers.
	// ---------------------------------------------------------

	for w := 0; w < numWorkers; w++ {

		wg.Add(1)

		go func(workerID int) {

			defer wg.Done()

			rng := rand.New(
				rand.NewSource(int64(workerID + 1)))

			// All workers begin together.
			<-start

			for iter := 0; iter < itersPerWork; iter++ {

				i := rng.Intn(numObjects)
				j := rng.Intn(numObjects)

				operation := rng.Intn(numMethods)

				host := pool[i]
				guest := pool[j]

				switch operation {

				// ---------------------------------------------
				// Pair-lock operations
				// ---------------------------------------------

				case 0:
					// AreEqual()
					//
					// Includes host == guest.
					//
					// Reversed pairs are naturally generated
					// by independent random index selection.

					_, err := host.AreEqual(guest)

					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"AreEqual(%d,%d): %w",
							workerID,
							iter,
							i,
							j,
							err))

						return
					}

				case 1:
					// CopyIn()
					//
					// Includes:
					//
					// pool[i].CopyIn(pool[i])
					//
					// An invalid source may legitimately
					// cause an error.

					_ = host.CopyIn(guest)

				case 2:
					// CopyOut()
					//
					// Includes self-copy and reversed
					// source/destination combinations.
					//
					// An invalid source may legitimately
					// cause an error.

					_ = host.CopyOut(guest)

				// ---------------------------------------------
				// Single-lock write operations
				// ---------------------------------------------

				case 3:
					host.SetLeadingMinusSign()

				case 4:
					host.SetLeadingPlusSign()

				case 5:
					host.SetImpliedPlusSign()

				case 6:
					host.SetLeadingTrailingParenSigns()

				case 7:
					host.SetInvalidLeadingSign()

				// ---------------------------------------------
				// Single-lock read operations
				// ---------------------------------------------

				case 8:
					// Invalid objects legitimately return
					// an error.

					_, _ = host.GetSignState()

				case 9:
					_ = host.IsLeadingMinus()

				case 10:
					_ = host.IsLeadingPlus()

				case 11:
					_ = host.IsImpliedPlusSign()

				case 12:
					_ = host.IsValidNoError()

				case 13:
					_ = host.IsLeadingTrailingParen()

				case 14:
					_ = host.String()

				case 15:
					// CloneNoError() returns a new object.
					//
					// The clone must never alias its source.

					clone := host.CloneNoError()

					if clone == nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"CloneNoError() returned nil",
							workerID,
							iter))

						return
					}

					if clone == host {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"CloneNoError() returned "+
								"the original object",
							workerID,
							iter))

						return
					}

					// Exercise the independent clone.

					_ = clone.IsValidNoError()
					_ = clone.String()
				}
			}

		}(w)
	}

	// ---------------------------------------------------------
	// Release all workers simultaneously.
	// ---------------------------------------------------------

	close(start)

	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	// ---------------------------------------------------------
	// Detect possible deadlocks.
	// ---------------------------------------------------------

	timer := time.NewTimer(15 * time.Second)

	defer timer.Stop()

	select {

	case <-done:
		// All workers completed.

	case <-timer.C:

		t.Fatal(
			"timed out waiting for LeadingNumericSignType " +
				"pool workers (possible deadlock)")
	}

	// ---------------------------------------------------------
	// Report unexpected worker errors.
	// ---------------------------------------------------------

	select {

	case err := <-failCh:
		t.Fatal(err)

	default:
	}

	// ---------------------------------------------------------
	// Final pool validation.
	//
	// All workers have completed, so no concurrent mutations
	// are occurring during these checks.
	// ---------------------------------------------------------

	for i, obj := range pool {

		if obj == nil {
			t.Fatalf(
				"pool[%d] is nil after stress test",
				i)
		}

		// Re-acquire the mutex directly.
		//
		// This verifies that no worker left the object's
		// mutex locked.

		obj.mu.Lock()

		isValid := obj.isValid
		signState := obj.signState

		obj.mu.Unlock()

		// Validate the final internal state.

		switch signState {

		case InvalidLeadingNumericSignState:

			if isValid {
				t.Fatalf(
					"pool[%d]: invalid sign state "+
						"has isValid=true",
					i)
			}

		case LeadingMinusSign,
			LeadingPlusSign,
			ImpliedPlusSign,
			LeadingTrailingParenSigns:

			if !isValid {
				t.Fatalf(
					"pool[%d]: valid sign state %v "+
						"has isValid=false",
					i,
					signState)
			}

		default:

			t.Fatalf(
				"pool[%d]: unexpected sign state %d",
				i,
				signState)
		}

		// Verify the public validation method agrees
		// with the final internal state.

		if obj.IsValidNoError() != isValid {

			t.Fatalf(
				"pool[%d]: IsValidNoError() "+
					"disagrees with isValid flag",
				i)
		}

		// Verify public sign-state retrieval.

		state, err := obj.GetSignState()

		if isValid {

			if err != nil {
				t.Fatalf(
					"pool[%d]: GetSignState() "+
						"unexpected error: %v",
					i,
					err)
			}

			if state != signState {
				t.Fatalf(
					"pool[%d]: sign-state mismatch: "+
						"expected %v, got %v",
					i,
					signState,
					state)
			}

		} else {

			if err == nil {
				t.Fatalf(
					"pool[%d]: expected GetSignState() "+
						"error for invalid object",
					i)
			}

			if state != InvalidLeadingNumericSignState {
				t.Fatalf(
					"pool[%d]: invalid object returned "+
						"unexpected state %v",
					i,
					state)
			}
		}
	}
}
