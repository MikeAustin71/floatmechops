package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericValueTypeUtil040 provides internal invalidation
// utilities for NumericValueType objects.
type numericValueTypeUtil040 struct{}

// setInvalidNumericValueType resets the incoming NumericValueType
// object to an invalid state by clearing its member variable
// values.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.  A
// nil input object is also rejected with an error.
//
// # Input Parameters
//
// nvt *NumericValueType
// Pointer to the NumericValueType object being reset to the
// invalid state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nvtUtil40 *numericValueTypeUtil040) setInvalidNumericValueType(
	nvt *NumericValueType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0004000.go",
		"numericValueTypeUtil040",
		"setInvalidNumericValueType()")

	if nvtUtil40 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nvtUtil40", "", "", "",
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
