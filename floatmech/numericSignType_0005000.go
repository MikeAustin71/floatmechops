package floatmech

// numericSignTypeUtil050 provides internal state accessor
// utilities for [NumericSignType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns the zero
// value or performs no action instead of panicking.
type numericSignTypeUtil050 struct{}

// getSignState returns the host [NumericSignType] object's
// encapsulated sign state value.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// nst *NumericSignType
// Pointer to the [NumericSignType] object whose sign state is
// read.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// NumericSignState
// Returns the host object's encapsulated sign state value.  If
// either the pointer receiver or the 'nst' parameter is nil,
// the zero value [InvalidNumericSignState] is returned.
func (nstUtil50 *numericSignTypeUtil050) getSignState(
	nst *NumericSignType) NumericSignState {

	if nstUtil50 == nil {
		return InvalidNumericSignState
	}

	if nst == nil {
		return InvalidNumericSignState
	}

	return nst.signState
}

// setSignState stores the incoming sign state value on the host
// [NumericSignType] object and refreshes the host object's
// 'isValid' flag.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// nst *NumericSignType
// Pointer to the [NumericSignType] object whose sign state is
// updated.  This parameter must be a non-nil pointer.
//
// signState NumericSignState
// The enumerated sign state value to store on the host object.
//
// # Return Parameters
//
// None.
func (nstUtil50 *numericSignTypeUtil050) setSignState(
	nst *NumericSignType,
	signState NumericSignState) {

	if nstUtil50 == nil {
		return
	}

	if nst == nil {
		return
	}

	nst.signState = signState

	if signState == InvalidNumericSignState {
		nst.isValid = false
	} else {
		nst.isValid = true
	}
}
