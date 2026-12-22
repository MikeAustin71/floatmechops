package floatmech

import (
	"sync"
	"testing"
)

// TestNumericValueType_ConcurrentReadWrite_00030 exercises
// concurrent readers and writers against a single shared
// NumericValueType object.  The test is designed to be run under
// the race detector so any unsynchronized access to the
// encapsulated value type state is reported immediately.  The
// final consistency assertion verifies that the object remains
// usable and internally consistent after heavy concurrent
// mutation.
func TestNumericValueType_ConcurrentReadWrite_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nvtShared := new(NumericValueType).NewNumericValueType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				nvtShared.SetInteger()

				_ = nvtShared.IsInteger()

				_ = nvtShared.String()

				_ = nvtShared.IsValidNoError()

				nvtShared.SetFloatingPoint()

				_ = nvtShared.IsFloatingPoint()

				_, _ = nvtShared.GetValueType()
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				clone := nvtShared.CloneNoError()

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

	if !nvtShared.IsValidNoError() {
		t.Errorf("shared object became invalid after concurrent access")
		return
	}

	if nvtShared.String() != "IntegerValue" &&
		nvtShared.String() != "FloatingPointValue" {

		t.Errorf("shared object value type after concurrent access = %s; want IntegerValue or FloatingPointValue", nvtShared.String())
		return
	}

	return
}

// TestNumericValueType_ConcurrentCopy_00030 exercises concurrent
// CopyIn() and CopyOut() operations between two shared objects.
// The test is designed to be run under the race detector.  It
// verifies that the identical-pointer guards prevent self-deadlocks
// and that no data races occur during concurrent cross-copying.
func TestNumericValueType_ConcurrentCopy_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nvtA := new(NumericValueType).NewNumericValueType()
	nvtB := new(NumericValueType).NewNumericValueType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				_ = nvtA.CopyIn(nvtB)

				_ = nvtA.CopyOut(nvtB)

				_ = nvtA.CopyIn(nvtA)

				_ = nvtA.CopyOut(nvtA)
			}
		}()
	}

	wg.Wait()

	return
}

// TestNumericValueType_ConcurrentStateTransition_00030 exercises
// concurrent state transitions across valid, invalid and re-
// valid states on a single shared object.  The test verifies
// that the mutex-guarded state transitions remain consistent and
// that the object never deadlocks, even when writers race to
// toggle the 'isValid' flag concurrently.
func TestNumericValueType_ConcurrentStateTransition_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nvtShared := new(NumericValueType).NewNumericValueType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				nvtShared.SetInvalidNumericValueType()

				_ = nvtShared.IsValidNoError()

				_, _ = nvtShared.GetValueType()

				nvtShared.SetFractionPart()

				_ = nvtShared.IsFractionPart()

				_ = nvtShared.String()
			}
		}()
	}

	wg.Wait()

	if !nvtShared.IsValidNoError() {
		t.Errorf("shared object became permanently invalid after concurrent state transitions")
		return
	}

	return
}

// TestNumericValueType_ConcurrentEqualCopy_00030 exercises
// concurrent AreEqual(), CopyIn() and CopyOut() operations
// against two shared objects.  The test verifies that the
// identical-pointer guards hold under race conditions and that
// the objects remain internally consistent after the concurrent
// operations complete.
func TestNumericValueType_ConcurrentEqualCopy_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	nvtA := new(NumericValueType).NewNumericValueType()
	nvtB := new(NumericValueType).NewNumericValueType()

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				nvtA.SetInteger()

				nvtB.SetScientificNotation()

				_, _ = nvtA.AreEqual(nvtB)

				_, _ = nvtB.AreEqual(nvtA)

				_ = nvtA.CopyIn(nvtB)

				_ = nvtB.CopyOut(nvtA)
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				_ = nvtA.CopyOut(nvtA)

				_ = nvtB.CopyIn(nvtB)

				_, _ = nvtA.AreEqual(nvtA)

				clone := nvtB.CloneNoError()

				if clone == nil {
					t.Errorf("CloneNoError() returned nil object during concurrent access")
					return
				}
			}
		}()
	}

	wg.Wait()

	if !nvtA.IsValidNoError() {
		t.Errorf("object A became invalid after concurrent operations")
		return
	}

	if !nvtB.IsValidNoError() {
		t.Errorf("object B became invalid after concurrent operations")
		return
	}

	return
}
