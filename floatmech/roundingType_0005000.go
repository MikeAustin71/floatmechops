package floatmech

// roundingTypeUtil050 provides internal state accessor
// utilities for [RoundingType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns the zero
// value or performs no action instead of panicking.
type roundingTypeUtil050 struct{}

// getRoundingState returns the host [RoundingType] object's
// encapsulated rounding mode value.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// rt *RoundingType
// Pointer to the [RoundingType] object whose rounding mode is
// read.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// RoundingTypeState
// Returns the host object's encapsulated rounding mode value.
// If either the pointer receiver or the 'rt' parameter is nil,
// the invalid sentinel [InvalidRoundingTypeState] is returned.
func (rtUtil50 *roundingTypeUtil050) getRoundingState(
	rt *RoundingType) RoundingTypeState {

	if rtUtil50 == nil {
		return InvalidRoundingTypeState
	}

	if rt == nil {
		return InvalidRoundingTypeState
	}

	return rt.roundingState
}

// setRoundingState stores the incoming rounding mode value on
// the host [RoundingType] object and refreshes the host
// object's 'isValid' flag.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// rt *RoundingType
// Pointer to the [RoundingType] object whose rounding mode is
// updated.  This parameter must be a non-nil pointer.
//
// roundingState RoundingTypeState
// The enumerated rounding mode value to store on the host
// object.
//
// # Return Parameters
//
// None.
func (rtUtil50 *roundingTypeUtil050) setRoundingState(
	rt *RoundingType,
	roundingState RoundingTypeState) {

	if rtUtil50 == nil {
		return
	}

	if rt == nil {
		return
	}

	rt.roundingState = roundingState

	if roundingState == InvalidRoundingTypeState {
		rt.isValid = false
	} else {
		rt.isValid = true
	}
}
