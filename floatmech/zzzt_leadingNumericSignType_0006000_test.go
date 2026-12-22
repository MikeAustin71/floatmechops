package floatmech

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// leadingNumericSignTypeABBA0006000Run is private to this test
// series.  Each iteration uses fresh, valid objects and releases
// two workers through the same start barrier.  Scheduling
// overlap is not guaranteed.
func leadingNumericSignTypeABBA0006000Run(
	t *testing.T,
	first func(a, b *LeadingNumericSignType) error,
	second func(a, b *LeadingNumericSignType) error,
	check func(a, b *LeadingNumericSignType, initialA, initialB LeadingNumericSignState) error,
) {
	t.Helper()

	const iterations = 5000
	const deadline = 30 * time.Second

	result := make(chan error, 1)

	go func() {
		for iteration := 0; iteration < iterations; iteration++ {
			// Alternate initial states so every enumerated
			// sign state is tested as a copy source.
			initialA, initialB := LeadingMinusSign, LeadingPlusSign
			if iteration%2 != 0 {
				initialA, initialB = LeadingPlusSign, LeadingMinusSign
			}

			a, err := new(LeadingNumericSignType).
				NewLeadingNumericSignTypeFromState(initialA)
			if err != nil || a == nil {
				result <- fmt.Errorf("iteration %d: initialize a: object=%v error=%v", iteration, a, err)
				return
			}
			b, err := new(LeadingNumericSignType).
				NewLeadingNumericSignTypeFromState(initialB)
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

// leadingNumericSignTypeABBA0006000CheckEqual checks both
// objects after workers have exited.  Public getters also
// confirm that the mutexes were released.
func leadingNumericSignTypeABBA0006000CheckEqual(
	a, b *LeadingNumericSignType, _, _ LeadingNumericSignState,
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
	if stateA != LeadingMinusSign && stateA != LeadingPlusSign {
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

// TestLeadingNumericSignType_CopyInABBA exercises opposing copy
// directions across two objects concurrently, verifying that the
// ordered pair-lock helper prevents AB-BA deadlocks.
func TestLeadingNumericSignType_CopyInABBA(t *testing.T) {
	leadingNumericSignTypeABBA0006000Run(t,
		func(a, b *LeadingNumericSignType) error { return a.CopyIn(b) },
		func(a, b *LeadingNumericSignType) error { return b.CopyIn(a) },
		leadingNumericSignTypeABBA0006000CheckEqual,
	)
}

// TestLeadingNumericSignType_CopyOutABBA exercises opposing copy
// directions across two objects concurrently, verifying that the
// ordered pair-lock helper prevents AB-BA deadlocks.
func TestLeadingNumericSignType_CopyOutABBA(t *testing.T) {
	leadingNumericSignTypeABBA0006000Run(t,
		func(a, b *LeadingNumericSignType) error { return a.CopyOut(b) },
		func(a, b *LeadingNumericSignType) error { return b.CopyOut(a) },
		leadingNumericSignTypeABBA0006000CheckEqual,
	)
}

// TestLeadingNumericSignType_MixedCopyABBA exercises opposite
// transfers through two different public methods concurrently.
func TestLeadingNumericSignType_MixedCopyABBA(t *testing.T) {
	leadingNumericSignTypeABBA0006000Run(t,
		func(a, b *LeadingNumericSignType) error { return a.CopyIn(b) },
		func(a, b *LeadingNumericSignType) error { return a.CopyOut(b) },
		leadingNumericSignTypeABBA0006000CheckEqual,
	)
}

// TestLeadingNumericSignType_SelfCopyConcurrent checks the
// self-copy fast paths while two workers simultaneously operate
// on the same receiver.
func TestLeadingNumericSignType_SelfCopyConcurrent(t *testing.T) {
	leadingNumericSignTypeABBA0006000Run(t,
		func(a, _ *LeadingNumericSignType) error { return a.CopyIn(a) },
		func(a, _ *LeadingNumericSignType) error { return a.CopyOut(a) },
		func(a, b *LeadingNumericSignType, initialA, initialB LeadingNumericSignState) error {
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
