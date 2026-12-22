package floatmech

// leadingNumericSignTypeUtil050 provides internal state
// accessor utilities for [LeadingNumericSignType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns the zero
// value or performs no action instead of panicking.
type leadingNumericSignTypeUtil050 struct{}

// getSignState returns the host [LeadingNumericSignType]
// object's encapsulated sign state value.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// lnst *LeadingNumericSignType
// Pointer to the [LeadingNumericSignType] object whose sign
// state is read.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// LeadingNumericSignState
// Returns the host object's encapsulated sign state value.  If
// either the pointer receiver or the 'lnst' parameter is nil,
// the zero value [InvalidLeadingNumericSignState] is returned.
func (lnstUtil50 *leadingNumericSignTypeUtil050) getSignState(
	lnst *LeadingNumericSignType) LeadingNumericSignState {

	if lnstUtil50 == nil {
		return InvalidLeadingNumericSignState
	}

	if lnst == nil {
		return InvalidLeadingNumericSignState
	}

	return lnst.signState
}

// setSignState stores the incoming sign state value on the host
// [LeadingNumericSignType] object and refreshes the host
// object's 'isValid' flag.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// lnst *LeadingNumericSignType
// Pointer to the [LeadingNumericSignType] object whose sign
// state is updated.  This parameter must be a non-nil pointer.
//
// signState LeadingNumericSignState
// The enumerated sign state value to store on the host object.
//
// # Return Parameters
//
// None.
func (lnstUtil50 *leadingNumericSignTypeUtil050) setSignState(
	lnst *LeadingNumericSignType,
	signState LeadingNumericSignState) {

	if lnstUtil50 == nil {
		return
	}

	if lnst == nil {
		return
	}

	lnst.signState = signState

	if signState == InvalidLeadingNumericSignState {
		lnst.isValid = false
	} else {
		lnst.isValid = true
	}
}
