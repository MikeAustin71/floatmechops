package floatmech

// numericValueTypeUtil050 provides internal state
// accessor utilities for [NumericValueType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns the zero
// value or performs no action instead of panicking.
type numericValueTypeUtil050 struct{}

// getValueType returns the host [NumericValueType] object's
// encapsulated value type value.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// nvt *NumericValueType
// Pointer to the [NumericValueType] object whose value type is
// read.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// NumericValueTypeState
// Returns the host object's encapsulated value type value.  If
// either the pointer receiver or the 'nvt' parameter is nil,
// the zero value [InvalidNumericValueTypeState] is returned.
func (nvtUtil50 *numericValueTypeUtil050) getValueType(
	nvt *NumericValueType) NumericValueTypeState {

	if nvtUtil50 == nil {
		return InvalidNumericValueTypeState
	}

	if nvt == nil {
		return InvalidNumericValueTypeState
	}

	return nvt.valueType
}

// setValueType stores the incoming value type value on the host
// [NumericValueType] object and refreshes the host object's
// 'isValid' flag.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// # Input Parameters
//
// nvt *NumericValueType
// Pointer to the [NumericValueType] object whose value type is
// updated.  This parameter must be a non-nil pointer.
//
// valueType NumericValueTypeState
// The enumerated value type value to store on the host object.
//
// # Return Parameters
//
// None.
func (nvtUtil50 *numericValueTypeUtil050) setValueType(
	nvt *NumericValueType,
	valueType NumericValueTypeState) {

	if nvtUtil50 == nil {
		return
	}

	if nvt == nil {
		return
	}

	nvt.valueType = valueType

	if valueType == InvalidNumericValueTypeState {
		nvt.isValid = false
	} else {
		nvt.isValid = true
	}
}
