package floatmech

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

// numStrNumSymbolDtoABBA0005000Run is private to this test series.
// Each iteration uses fresh, zero-valued objects and releases two
// workers through the same start barrier.  Scheduling overlap is not
// guaranteed; the barrier only maximizes the opportunity for the two
// workers to collide on the same pair of orderedFloatMechMutex
// objects.  A deadlock would block wg.Wait() forever, so the deadline
// guard below converts a hang into a visible test failure.
func numStrNumSymbolDtoABBA0005000Run(
	t *testing.T,
	first func(a, b *NumStrNumSymbolDto) error,
	second func(a, b *NumStrNumSymbolDto) error,
	check func(a, b *NumStrNumSymbolDto) error,
) {
	t.Helper()

	const iterations = 5000
	const deadline = 30 * time.Second

	result := make(chan error, 1)

	go func() {
		for iteration := range iterations {
			a := new(NumStrNumSymbolDto)
			b := new(NumStrNumSymbolDto)

			start := make(chan struct{})
			errs := make(chan error, 2)
			var wg sync.WaitGroup
			wg.Add(2)

			go func() {
				defer wg.Done()
				<-start
				if err := first(a, b); err != nil {
					errs <- fmt.Errorf("first operation: %w", err)
				}
			}()

			go func() {
				defer wg.Done()
				<-start
				if err := second(a, b); err != nil {
					errs <- fmt.Errorf("second operation: %w", err)
				}
			}()

			close(start)
			wg.Wait()
			close(errs)

			for err := range errs {
				result <- fmt.Errorf("iteration %d: %w", iteration, err)
				return
			}

			if err := check(a, b); err != nil {
				result <- fmt.Errorf("iteration %d: %w", iteration, err)
				return
			}
		}
		result <- nil
	}()

	timer := time.NewTimer(deadline)
	defer timer.Stop()

	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-timer.C:
		t.Fatalf("%s: exceeded %s (possible deadlock)", t.Name(), deadline)
	}
}

// numStrNumSymbolDtoABBA0005000CheckConverged confirms both objects
// hold identical five-flag state after the concurrent copies complete
// and verifies the public getters agree with the internal member
// variables.  Because every getter acquires its object's mutex, a
// successful getter call also proves that worker left the mutex
// unlocked.
func numStrNumSymbolDtoABBA0005000CheckConverged(
	a, b *NumStrNumSymbolDto,
) error {
	if a == nil || b == nil {
		return fmt.Errorf("converged check received a nil object: a=%v b=%v", a, b)
	}

	flags := [5]struct {
		name string
		get  func(*NumStrNumSymbolDto) (bool, error)
	}{
		{"hasLeadingPlusSign", (*NumStrNumSymbolDto).GetHasLeadingPlusSign},
		{"hasLeadingMinusSign", (*NumStrNumSymbolDto).GetHasLeadingMinusSign},
		{"hasLeadingParenSign", (*NumStrNumSymbolDto).GetHasLeadingParenSign},
		{"hasTrailingParenSign", (*NumStrNumSymbolDto).GetHasTrailingParenSign},
		{"hasLeadingTrailingParenSigns", (*NumStrNumSymbolDto).GetHasLeadingTrailingParenSigns},
	}

	for _, flag := range flags {
		valueA, err := flag.get(a)
		if err != nil {
			return fmt.Errorf("%s getter on object a: %w", flag.name, err)
		}
		valueB, err := flag.get(b)
		if err != nil {
			return fmt.Errorf("%s getter on object b: %w", flag.name, err)
		}
		if valueA != valueB {
			return fmt.Errorf("%s did not converge: a=%v b=%v", flag.name, valueA, valueB)
		}
	}

	return nil
}

// TestNumStrNumSymbolDto_PairPoolNoDeadlockOrRace is an integration
// stress test using a shared pool of NumStrNumSymbolDto objects.
//
// Multiple goroutines randomly execute CopyIn(), CopyOut(), single-lock
// setter and getter operations, and CloneNoError() calls against the
// same objects.  Because the pool objects are allocated independently,
// their orderedFloatMechMutex lockID() values are unrelated to their
// pool indices, so the random (i, j) index selection produces genuine
// AB-BA lock-order collisions that only the lock-ordering helper can
// resolve safely.
//
// Test objectives:
//
//  1. Detect AB-BA and N-way deadlocks.
//  2. Verify self-copy operations do not deadlock.
//  3. Detect concurrent data races under go test -race.
//  4. Exercise concurrent writes against the five boolean flags.
//  5. Verify all workers complete within the deadline.
//  6. Verify every pool mutex remains accessible after the workers exit.
//  7. Verify final flag state is consistent across all five getters.
//
// RUN FROM CLI:
//
// go test -race -run '^TestNumStrNumSymbolDto_PairPoolNoDeadlockOrRace$' -count=10 -timeout=60s
func TestNumStrNumSymbolDto_PairPoolNoDeadlockOrRace(t *testing.T) {

	const (
		numObjects   = 10
		numWorkers   = 12
		itersPerWork = 3000
		numMethods   = 9
	)

	pool := make([]*NumStrNumSymbolDto, numObjects)

	for i := range pool {
		pool[i] = new(NumStrNumSymbolDto)
		if pool[i] == nil {
			t.Fatalf("pool initialization failed at index %d", i)
		}
	}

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

	for w := range numWorkers {

		wg.Add(1)

		go func(workerID int) {

			defer wg.Done()

			rng := rand.New(rand.NewSource(int64(workerID + 1)))

			<-start

			for iter := range itersPerWork {

				i := rng.Intn(numObjects)
				j := rng.Intn(numObjects)

				operation := rng.Intn(numMethods)

				host := pool[i]
				guest := pool[j]

				switch operation {

				case 0:
					// CopyIn() including the self-copy case
					// pool[i].CopyIn(pool[i]).  Reversed
					// (i, j) pairs are generated naturally by
					// independent random index selection.
					err := host.CopyIn(guest)
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"CopyIn(%d,%d): %w",
							workerID, iter, i, j, err))
						return
					}

				case 1:
					// CopyOut() including self-copy and
					// reversed source/destination pairs.
					err := host.CopyOut(guest)
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"CopyOut(%d,%d): %w",
							workerID, iter, i, j, err))
						return
					}

				case 2:
					err := host.SetOverrideLeadingPlusSign(true)
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"SetOverrideLeadingPlusSign(%d): %w",
							workerID, iter, i, err))
						return
					}

				case 3:
					err := host.SetOverrideLeadingMinusSign(true)
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"SetOverrideLeadingMinusSign(%d): %w",
							workerID, iter, i, err))
						return
					}

				case 4:
					err := host.SetOverrideLeadingParenSign(true)
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"SetOverrideLeadingParenSign(%d): %w",
							workerID, iter, i, err))
						return
					}

				case 5:
					err := host.SetOverrideTrailingParenSign(true)
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"SetOverrideTrailingParenSign(%d): %w",
							workerID, iter, i, err))
						return
					}

				case 6:
					err := host.SetOverrideLeadingTrailingParenSigns(true)
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"SetOverrideLeadingTrailingParenSigns(%d): %w",
							workerID, iter, i, err))
						return
					}

				case 7:
					_, err := host.GetHasLeadingPlusSign()
					if err != nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"GetHasLeadingPlusSign(%d): %w",
							workerID, iter, i, err))
						return
					}

				case 8:
					clone := host.CloneNoError()
					if clone == nil {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"CloneNoError() returned nil",
							workerID, iter))
						return
					}
					if clone == host {
						reportFailure(fmt.Errorf(
							"worker %d iteration %d: "+
								"CloneNoError() returned "+
								"the original object",
							workerID, iter))
						return
					}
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
		t.Fatal("timed out waiting for NumStrNumSymbolDto " +
			"pool workers (possible deadlock)")
	}

	select {
	case err := <-failCh:
		t.Fatal(err)
	default:
	}

	for i, obj := range pool {

		if obj == nil {
			t.Fatalf("pool[%d] is nil after stress test", i)
		}

		obj.mu.Lock()

		flags := [5]bool{
			obj.hasLeadingPlusSign,
			obj.hasLeadingMinusSign,
			obj.hasLeadingParenSign,
			obj.hasTrailingParenSign,
			obj.hasLeadingTrailingParenSigns,
		}

		obj.mu.Unlock()

		plusSign, err := obj.GetHasLeadingPlusSign()
		if err != nil {
			t.Fatalf("pool[%d]: GetHasLeadingPlusSign() unexpected error: %v", i, err)
			return
		}
		if plusSign != flags[0] {
			t.Fatalf("pool[%d]: hasLeadingPlusSign mismatch: internal=%v getter=%v",
				i, flags[0], plusSign)
			return
		}

		minusSign, err := obj.GetHasLeadingMinusSign()
		if err != nil {
			t.Fatalf("pool[%d]: GetHasLeadingMinusSign() unexpected error: %v", i, err)
			return
		}
		if minusSign != flags[1] {
			t.Fatalf("pool[%d]: hasLeadingMinusSign mismatch: internal=%v getter=%v",
				i, flags[1], minusSign)
			return
		}

		leadingParen, err := obj.GetHasLeadingParenSign()
		if err != nil {
			t.Fatalf("pool[%d]: GetHasLeadingParenSign() unexpected error: %v", i, err)
			return
		}
		if leadingParen != flags[2] {
			t.Fatalf("pool[%d]: hasLeadingParenSign mismatch: internal=%v getter=%v",
				i, flags[2], leadingParen)
			return
		}

		trailingParen, err := obj.GetHasTrailingParenSign()
		if err != nil {
			t.Fatalf("pool[%d]: GetHasTrailingParenSign() unexpected error: %v", i, err)
			return
		}
		if trailingParen != flags[3] {
			t.Fatalf("pool[%d]: hasTrailingParenSign mismatch: internal=%v getter=%v",
				i, flags[3], trailingParen)
			return
		}

		bothParens, err := obj.GetHasLeadingTrailingParenSigns()
		if err != nil {
			t.Fatalf("pool[%d]: GetHasLeadingTrailingParenSigns() unexpected error: %v", i, err)
			return
		}
		if bothParens != flags[4] {
			t.Fatalf("pool[%d]: hasLeadingTrailingParenSigns mismatch: internal=%v getter=%v",
				i, flags[4], bothParens)
			return
		}
	}
}

// TestNumStrNumSymbolDto_CopyInABBA exercises opposing copy directions
// between two independent objects.  Two workers are released through the
// same start barrier; one calls a.CopyIn(b) while the other calls
// b.CopyIn(a).  The pair-locking helper must serialize the two
// acquisitions so no deadlock or data race occurs.
//
// RUN FROM CLI:
//
// go test -race -run '^TestNumStrNumSymbolDto_CopyInABBA$' -count=10 -timeout=60s
func TestNumStrNumSymbolDto_CopyInABBA(t *testing.T) {
	numStrNumSymbolDtoABBA0005000Run(t,
		func(a, b *NumStrNumSymbolDto) error { return a.CopyIn(b) },
		func(a, b *NumStrNumSymbolDto) error { return b.CopyIn(a) },
		numStrNumSymbolDtoABBA0005000CheckConverged,
	)
}

// TestNumStrNumSymbolDto_CopyOutABBA exercises opposing copy directions
// between two independent objects.  One worker calls a.CopyOut(b) while
// the other calls b.CopyOut(a).
//
// RUN FROM CLI:
//
// go test -race -run '^TestNumStrNumSymbolDto_CopyOutABBA$' -count=10 -timeout=60s
func TestNumStrNumSymbolDto_CopyOutABBA(t *testing.T) {
	numStrNumSymbolDtoABBA0005000Run(t,
		func(a, b *NumStrNumSymbolDto) error { return a.CopyOut(b) },
		func(a, b *NumStrNumSymbolDto) error { return b.CopyOut(a) },
		numStrNumSymbolDtoABBA0005000CheckConverged,
	)
}

// TestNumStrNumSymbolDto_MixedCopyABBA exercises opposite transfers
// through two different public copy methods: one worker calls
// a.CopyIn(b) while the other calls a.CopyOut(b).  Both operations
// contend on the same pair of objects.
//
// RUN FROM CLI:
//
// go test -race -run '^TestNumStrNumSymbolDto_MixedCopyABBA$' -count=10 -timeout=60s
func TestNumStrNumSymbolDto_MixedCopyABBA(t *testing.T) {
	numStrNumSymbolDtoABBA0005000Run(t,
		func(a, b *NumStrNumSymbolDto) error { return a.CopyIn(b) },
		func(a, b *NumStrNumSymbolDto) error { return a.CopyOut(b) },
		numStrNumSymbolDtoABBA0005000CheckConverged,
	)
}

// TestNumStrNumSymbolDto_SelfCopyConcurrent checks the self-copy fast
// paths while two workers simultaneously operate on the same receiver.
// CopyIn() and CopyOut() both short-circuit when source and destination
// are the same object, so no pair lock is acquired and the receiver's
// single mutex is the only synchronization point.
//
// RUN FROM CLI:
//
// go test -race -run '^TestNumStrNumSymbolDto_SelfCopyConcurrent$' -count=10 -timeout=60s
func TestNumStrNumSymbolDto_SelfCopyConcurrent(t *testing.T) {
	numStrNumSymbolDtoABBA0005000Run(t,
		func(a, _ *NumStrNumSymbolDto) error { return a.CopyIn(a) },
		func(a, _ *NumStrNumSymbolDto) error { return a.CopyOut(a) },
		func(a, b *NumStrNumSymbolDto) error {
			if a == nil || b == nil {
				return fmt.Errorf("self-copy check received a nil object: a=%v b=%v", a, b)
			}
			return nil
		},
	)
}
