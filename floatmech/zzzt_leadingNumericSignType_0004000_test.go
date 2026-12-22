package floatmech

import (
	"sync"
	"testing"
)

// TestLeadingNumericSignType_ConcurrentReadWrite_00030 exercises
// concurrent readers and writers against a single shared
// LeadingNumericSignType object.  The test is designed to be run
// under the race detector so any unsynchronized access to the
// encapsulated sign state is reported immediately.  The final
// consistency assertion verifies that the object remains usable
// and internally consistent after heavy concurrent mutation.
func TestLeadingNumericSignType_ConcurrentReadWrite_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	lnstShared := new(LeadingNumericSignType).NewLeadingNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				lnstShared.SetLeadingMinusSign()

				_ = lnstShared.IsLeadingMinus()

				_ = lnstShared.String()

				_ = lnstShared.IsValidNoError()

				lnstShared.SetLeadingPlusSign()

				_ = lnstShared.IsLeadingPlus()

				_, _ = lnstShared.GetSignState()
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				clone := lnstShared.CloneNoError()

				if clone == nil {
					t.Errorf("CloneNoError() returned nil object during concurrent access")
					return
				}

				_ = clone.String()

				_ = clone.IsValidNoError()

				_ = clone.CloneNoError()

				_, _ = clone.CloneOnError()
			}
		}()
	}

	wg.Wait()

	if !lnstShared.IsValidNoError() {
		t.Errorf("shared object became invalid after concurrent access")
		return
	}

	if lnstShared.String() != "LeadingMinus" &&
		lnstShared.String() != "LeadingPlus" {

		t.Errorf("shared object sign state after concurrent access = %s; want LeadingMinus or LeadingPlus", lnstShared.String())
		return
	}

	return
}

// TestLeadingNumericSignType_ConcurrentCopy_00030 exercises
// concurrent CopyIn() and CopyOut() operations between two
// shared objects.  The test is designed to be run under the race
// detector.  It verifies that the identical-pointer guards
// prevent self-deadlocks and that no data races occur during
// concurrent cross-copying.
func TestLeadingNumericSignType_ConcurrentCopy_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	lnstA := new(LeadingNumericSignType).NewLeadingNumericSignType()
	lnstB := new(LeadingNumericSignType).NewLeadingNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				_ = lnstA.CopyIn(lnstB)

				_ = lnstA.CopyOut(lnstB)

				_ = lnstA.CopyIn(lnstA)

				_ = lnstA.CopyOut(lnstA)
			}
		}()
	}

	wg.Wait()

	if !lnstA.IsValidNoError() {
		t.Errorf("object A became invalid after concurrent copy operations")
		return
	}

	if !lnstB.IsValidNoError() {
		t.Errorf("object B became invalid after concurrent copy operations")
		return
	}

	return
}

// TestLeadingNumericSignType_ConcurrentStateTransition_00030
// exercises concurrent state transitions across valid, invalid
// and re-valid states on a single shared object.  The test
// verifies that the mutex-guarded state transitions remain
// consistent and that the object never deadlocks, even when
// writers race to toggle the 'isValid' flag concurrently.
func TestLeadingNumericSignType_ConcurrentStateTransition_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	lnstShared := new(LeadingNumericSignType).NewLeadingNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				lnstShared.SetInvalidLeadingSign()

				_ = lnstShared.IsValidNoError()

				_, _ = lnstShared.GetSignState()

				lnstShared.SetLeadingTrailingParenSigns()

				_ = lnstShared.IsLeadingTrailingParen()

				_ = lnstShared.String()
			}
		}()
	}

	wg.Wait()

	if !lnstShared.IsValidNoError() {
		t.Errorf("shared object became permanently invalid after concurrent state transitions")
		return
	}

	return
}

// TestLeadingNumericSignType_ConcurrentEqualCopy_00030 exercises
// concurrent AreEqual(), CopyIn() and CopyOut() operations
// against two shared objects.  The test verifies that the
// identical-pointer guards hold under race conditions and that
// the objects remain internally consistent after the concurrent
// operations complete.
func TestLeadingNumericSignType_ConcurrentEqualCopy_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	lnstA := new(LeadingNumericSignType).NewLeadingNumericSignType()
	lnstB := new(LeadingNumericSignType).NewLeadingNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				lnstA.SetLeadingMinusSign()

				lnstB.SetLeadingPlusSign()

				_, _ = lnstA.AreEqual(lnstB)

				_, _ = lnstB.AreEqual(lnstA)

				_ = lnstA.CopyIn(lnstB)

				_ = lnstB.CopyOut(lnstA)
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				_ = lnstA.CopyOut(lnstA)

				_ = lnstB.CopyIn(lnstB)

				_, _ = lnstA.AreEqual(lnstA)

				clone := lnstB.CloneNoError()

				if clone == nil {
					t.Errorf("CloneNoError() returned nil object during concurrent access")
					return
				}
			}
		}()
	}

	wg.Wait()

	if !lnstA.IsValidNoError() {
		t.Errorf("object A became invalid after concurrent operations")
		return
	}

	if !lnstB.IsValidNoError() {
		t.Errorf("object B became invalid after concurrent operations")
		return
	}

	return
}
