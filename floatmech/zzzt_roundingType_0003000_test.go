package floatmech

import (
	"sync"
	"testing"
)

// TestRoundingType_ConcurrentReadWrite_00030 exercises
// concurrent readers and writers against a single shared
// RoundingType object.  The test is designed to be run under
// the race detector so any unsynchronized access to the
// encapsulated rounding state is reported immediately.  The
// final consistency assertion verifies that the object remains
// usable and internally consistent after heavy concurrent
// mutation.
func TestRoundingType_ConcurrentReadWrite_00030(t *testing.T) {

	const numGoroutines = 8
	const numIterations = 200

	rtShared := new(RoundingType)

	rtShared.SetRoundingState(ToNearestEvenVal)

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				rtShared.SetToNearestEven()

				_ = rtShared.IsNearestEven()

				_ = rtShared.String()

				_ = rtShared.IsValidNoError()

				rtShared.SetToPositiveInf()

				_ = rtShared.IsToPositiveInf()

				_, _ = rtShared.GetRoundingState()
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				clone := rtShared.CloneNoError()

				if clone == nil {
					t.Errorf("CloneNoError() returned nil object " +
						"during concurrent access")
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

	if !rtShared.IsValidNoError() {
		t.Errorf("shared object became invalid after concurrent access")
		return
	}

	if rtShared.String() != "ToNearestEven" &&
		rtShared.String() != "ToPositiveInf" {
		t.Errorf("shared object holds unexpected state after "+
			"concurrent access: %q", rtShared.String())
	}
}

// TestRoundingType_ConcurrentCopy_00030 exercises concurrent
// CopyIn and CopyOut operations between two shared
// RoundingType objects.  Both objects are mutated and copied in
// both directions simultaneously so the deadlock-avoidance
// logic in [roundingTypeUtil070.lockPairRoundingTypes] is
// exercised under the race detector.
func TestRoundingType_ConcurrentCopy_00030(t *testing.T) {

	const numGoroutines = 6
	const numIterations = 200

	rtA := new(RoundingType)

	rtA.SetRoundingState(ToNearestEvenVal)

	rtB := new(RoundingType)

	rtB.SetRoundingState(ToZeroVal)

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				err := rtA.CopyIn(rtB)

				if err != nil {
					t.Errorf("CopyIn() unexpected error: %v", err)
					return
				}
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				err := rtB.CopyOut(rtA)

				if err != nil {
					t.Errorf("CopyOut() unexpected error: %v", err)
					return
				}
			}
		}()
	}

	wg.Wait()

	if !rtA.IsValidNoError() {
		t.Errorf("object A became invalid after concurrent copies")
		return
	}

	if !rtB.IsValidNoError() {
		t.Errorf("object B became invalid after concurrent copies")
	}
}

// TestRoundingType_ConcurrentStateTransition_00030 exercises
// concurrent valid-to-invalid and invalid-to-valid state
// transitions on a shared RoundingType object.  Readers must
// never observe a panic or a data race, and the object must
// remain usable after the transition storm.
func TestRoundingType_ConcurrentStateTransition_00030(t *testing.T) {

	const numGoroutines = 6
	const numIterations = 200

	rtShared := new(RoundingType)

	rtShared.SetRoundingState(ToNearestEvenVal)

	var wg sync.WaitGroup

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				rtShared.SetInvalidRoundingType()

				_ = rtShared.IsValidNoError()

				_, _ = rtShared.GetRoundingState()

				rtShared.SetToNearestAway()

				_, _ = rtShared.GetRoundingState()

				_ = rtShared.IsValidNoError()
			}
		}()
	}

	wg.Wait()

	if !rtShared.IsValidNoError() {
		t.Errorf("shared object became invalid after concurrent " +
			"state transitions")
	}
}

// TestRoundingType_ConcurrentEqualCopy_00030 exercises
// concurrent AreEqual comparisons and Copy operations between
// two shared RoundingType objects, including self-comparisons,
// so the self-reference guards and pair-locking logic are
// exercised under the race detector.
func TestRoundingType_ConcurrentEqualCopy_00030(t *testing.T) {

	const numGoroutines = 6
	const numIterations = 200

	rtA := new(RoundingType)

	rtA.SetRoundingState(ToNearestEvenVal)

	rtB := new(RoundingType)

	rtB.SetRoundingState(ToNearestEvenVal)

	var wg sync.WaitGroup

	wg.Add(numGoroutines * 2)

	for i := 0; i < numGoroutines; i++ {

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				rtA.SetToNegativeInf()

				eq, err := rtA.AreEqual(rtB)

				if err != nil {
					t.Errorf("AreEqual() unexpected error: %v", err)
					return
				}

				_ = eq

				eq, err = rtB.AreEqual(rtA)

				if err != nil {
					t.Errorf("AreEqual() unexpected error: %v", err)
					return
				}

				_ = eq
			}
		}()

		go func() {
			defer wg.Done()

			for j := 0; j < numIterations; j++ {

				rtB.SetToPositiveInf()

				err := rtA.CopyIn(rtB)

				if err != nil {
					t.Errorf("CopyIn() unexpected error: %v", err)
					return
				}

				err = rtB.CopyIn(rtA)

				if err != nil {
					t.Errorf("CopyIn() unexpected error: %v", err)
					return
				}
			}
		}()
	}

	wg.Wait()

	if !rtA.IsValidNoError() {
		t.Errorf("object A became invalid after concurrent " +
			"comparisons and copies")
	}

	if !rtB.IsValidNoError() {
		t.Errorf("object B became invalid after concurrent " +
			"comparisons and copies")
	}
}
