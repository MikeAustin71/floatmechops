package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericValueTypeUtil030 provides internal state-update
// utilities for NumericValueType objects.
type numericValueTypeUtil030 struct{}

// setDefaultNumericValueType resets the incoming NumericValueType
// object to a valid state with its encapsulated value type set
// to InvalidNumericValueTypeState.  Because the default state is
// the invalid state, the host object's 'isValid' flag is set to
// 'false'.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.  A
// nil input object is also rejected with an error.
//
// # Input Parameters
//
// nvt *NumericValueType
// Pointer to the NumericValueType object being reset to the
// default state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nvtUtil30 *numericValueTypeUtil030) setDefaultNumericValueType(
	nvt *NumericValueType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0003000.go",
		"numericValueTypeUtil030",
		"setDefaultNumericValueType()")

	if nvtUtil30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nvtUtil30", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nvt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nvt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nvt' is a nil pointer")
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	nvt.isValid = false
	nvt.valueType = InvalidNumericValueTypeState

	return nil
}
