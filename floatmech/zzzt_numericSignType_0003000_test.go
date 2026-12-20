package floatmech

import (
	"sync"
	"testing"
)

// TestNumericSignType_ConcurrentReadWrite_00030 exercises
// concurrent readers and writers against a single shared
// NumericSignType object.  The test is designed to be run under
// the race detector so any unsynchronized access to the
// encapsulated sign state is reported immediately.  The final
// consistency assertion verifies that the object remains usable
// and internally consistent after heavy concurrent mutation.
func TestNumericSignType_ConcurrentReadWrite_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nstShared := new(NumericSignType).NewNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				nstShared.SetNegativeSign()

				_ = nstShared.IsNegative()

				_ = nstShared.String()

				_ = nstShared.IsValidNoError()

				nstShared.SetPositiveSign()

				_ = nstShared.IsPositive()

				_, _ = nstShared.GetSignState()
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				clone := nstShared.CloneNoError()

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

	if !nstShared.IsValidNoError() {
		t.Errorf("shared object became invalid after concurrent access")
		return
	}

	if nstShared.String() != "Negative" &&
		nstShared.String() != "Positive" {

		t.Errorf("shared object sign state after concurrent access = %s; want Negative or Positive", nstShared.String())
		return
	}

	return
}

// TestNumericSignType_ConcurrentCopy_00030 exercises concurrent
// CopyIn() and CopyOut() operations between two shared objects.
// The test is designed to be run under the race detector.  It
// verifies that the identical-pointer guards prevent self-
// deadlocks and that no data races occur during concurrent
// cross-copying.
func TestNumericSignType_ConcurrentCopy_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nstA := new(NumericSignType).NewNumericSignType()
	nstB := new(NumericSignType).NewNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				_ = nstA.CopyIn(nstB)

				_ = nstA.CopyOut(nstB)

				_ = nstA.CopyIn(nstA)

				_ = nstA.CopyOut(nstA)
			}
		}()
	}

	wg.Wait()

	if !nstA.IsValidNoError() {
		t.Errorf("object A became invalid after concurrent copy operations")
		return
	}

	if !nstB.IsValidNoError() {
		t.Errorf("object B became invalid after concurrent copy operations")
		return
	}

	return
}

// TestNumericSignType_ConcurrentStateTransition_00030 exercises
// concurrent state transitions across valid, invalid and re-
// valid states on a single shared object.  The test verifies
// that the mutex-guarded state transitions remain consistent and
// that the object never deadlocks, even when writers race to
// toggle the 'isValid' flag concurrently.
func TestNumericSignType_ConcurrentStateTransition_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nstShared := new(NumericSignType).NewNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				nstShared.SetInvalidNumericSign()

				_ = nstShared.IsValidNoError()

				_, _ = nstShared.GetSignState()

				nstShared.SetPositiveSign()

				_ = nstShared.IsPositive()

				_ = nstShared.String()
			}
		}()
	}

	wg.Wait()

	if !nstShared.IsValidNoError() {
		t.Errorf("shared object became permanently invalid after concurrent state transitions")
		return
	}

	return
}

// TestNumericSignType_ConcurrentEqualCopy_00030 exercises
// concurrent AreEqual(), CopyIn() and CopyOut() operations
// against two shared objects.  The test verifies that the
// identical-pointer guards hold under race conditions and that
// the objects remain internally consistent after the concurrent
// operations complete.
func TestNumericSignType_ConcurrentEqualCopy_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nstA := new(NumericSignType).NewNumericSignType()
	nstB := new(NumericSignType).NewNumericSignType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				nstA.SetNegativeSign()

				nstB.SetPositiveSign()

				_, _ = nstA.AreEqual(nstB)

				_, _ = nstB.AreEqual(nstA)

				_ = nstA.CopyIn(nstB)

				_ = nstB.CopyOut(nstA)
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				_ = nstA.CopyOut(nstA)

				_ = nstB.CopyIn(nstB)

				_, _ = nstA.AreEqual(nstA)

				clone := nstB.CloneNoError()

				if clone == nil {
					t.Errorf("CloneNoError() returned nil object during concurrent access")
					return
				}
			}
		}()
	}

	wg.Wait()

	if !nstA.IsValidNoError() {
		t.Errorf("object A became invalid after concurrent operations")
		return
	}

	if !nstB.IsValidNoError() {
		t.Errorf("object B became invalid after concurrent operations")
		return
	}

	return
}
