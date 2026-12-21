package floatmech

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// numericSignTypeABBA0005000Run is private to this test series.
// Each iteration uses fresh, valid objects and releases two workers
// through the same start barrier. Scheduling overlap is not guaranteed.
func numericSignTypeABBA0005000Run(
	t *testing.T,
	first func(a, b *NumericSignType) error,
	second func(a, b *NumericSignType) error,
	check func(a, b *NumericSignType, initialA, initialB NumericSignState) error,
) {
	t.Helper()

	const iterations = 5000
	const deadline = 30 * time.Second

	result := make(chan error, 1)

	go func() {
		for iteration := 0; iteration < iterations; iteration++ {
			// Alternate initial states so both signs are tested as sources.
			initialA, initialB := PositiveSign, NegativeSign
			if iteration%2 != 0 {
				initialA, initialB = NegativeSign, PositiveSign
			}

			a, err := new(NumericSignType).NewNumericSignTypeFromState(initialA)
			if err != nil || a == nil {
				result <- fmt.Errorf("iteration %d: initialize a: object=%v error=%v", iteration, a, err)
				return
			}
			b, err := new(NumericSignType).NewNumericSignTypeFromState(initialB)
			if err != nil || b == nil {
				result <- fmt.Errorf("iteration %d: initialize b: object=%v error=%v", iteration, b, err)
				return
			}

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
			if err := check(a, b, initialA, initialB); err != nil {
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

// numericSignTypeABBA0005000CheckEqual checks both objects after workers
// have exited. Public getters also confirm that the mutexes were released.
func numericSignTypeABBA0005000CheckEqual(
	a, b *NumericSignType, _, _ NumericSignState,
) error {
	stateA, err := a.GetSignState()
	if err != nil {
		return fmt.Errorf("GetSignState(a): %w", err)
	}
	stateB, err := b.GetSignState()
	if err != nil {
		return fmt.Errorf("GetSignState(b): %w", err)
	}
	if stateA != stateB {
		return fmt.Errorf("copies did not converge: a=%v b=%v", stateA, stateB)
	}
	if stateA != PositiveSign && stateA != NegativeSign {
		return fmt.Errorf("unexpected resulting state: %v", stateA)
	}
	if !a.IsValidNoError() || !b.IsValidNoError() {
		return fmt.Errorf("one or both copied objects are invalid")
	}
	equal, err := a.AreEqual(b)
	if err != nil || !equal {
		return fmt.Errorf("AreEqual after copies: equal=%v error=%v", equal, err)
	}
	return nil
}

// TestNumericSignType_CopyInABBA exercises opposing copy directions.
func TestNumericSignType_CopyInABBA(t *testing.T) {
	numericSignTypeABBA0005000Run(t,
		func(a, b *NumericSignType) error { return a.CopyIn(b) },
		func(a, b *NumericSignType) error { return b.CopyIn(a) },
		numericSignTypeABBA0005000CheckEqual,
	)
}

// TestNumericSignType_CopyOutABBA exercises opposing copy directions.
func TestNumericSignType_CopyOutABBA(t *testing.T) {
	numericSignTypeABBA0005000Run(t,
		func(a, b *NumericSignType) error { return a.CopyOut(b) },
		func(a, b *NumericSignType) error { return b.CopyOut(a) },
		numericSignTypeABBA0005000CheckEqual,
	)
}

// TestNumericSignType_MixedCopyABBA exercises opposite transfers through
// two different public methods.
func TestNumericSignType_MixedCopyABBA(t *testing.T) {
	numericSignTypeABBA0005000Run(t,
		func(a, b *NumericSignType) error { return a.CopyIn(b) },
		func(a, b *NumericSignType) error { return a.CopyOut(b) },
		numericSignTypeABBA0005000CheckEqual,
	)
}

// TestNumericSignType_SelfCopyConcurrent checks the self-copy fast paths
// while two workers simultaneously operate on the same receiver.
func TestNumericSignType_SelfCopyConcurrent(t *testing.T) {
	numericSignTypeABBA0005000Run(t,
		func(a, _ *NumericSignType) error { return a.CopyIn(a) },
		func(a, _ *NumericSignType) error { return a.CopyOut(a) },
		func(a, b *NumericSignType, initialA, initialB NumericSignState) error {
			stateA, err := a.GetSignState()
			if err != nil {
				return fmt.Errorf("GetSignState(a): %w", err)
			}
			stateB, err := b.GetSignState()
			if err != nil {
				return fmt.Errorf("GetSignState(b): %w", err)
			}
			if stateA != initialA || stateB != initialB {
				return fmt.Errorf("self-copy changed state: a=%v (want %v), b=%v (want %v)",
					stateA, initialA, stateB, initialB)
			}
			if !a.IsValidNoError() || !b.IsValidNoError() {
				return fmt.Errorf("self-copy invalidated an object")
			}
			return nil
		},
	)
}
