package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericSignTypeUtil040 provides internal invalidation
// utilities for NumericSignType objects.
type numericSignTypeUtil040 struct{}

// setInvalidNumericSignType resets the incoming NumericSignType
// object to an invalid state by clearing its member variable
// values.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.  A
// nil input object is also rejected with an error.
//
// # Input Parameters
//
// nst *NumericSignType
// Pointer to the NumericSignType object being reset to the
// invalid state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nstUtil40 *numericSignTypeUtil040) setInvalidNumericSignType(
	nst *NumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0004000.go",
		"numericSignTypeUtil040",
		"setInvalidNumericSignType()")

	if nstUtil40 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil40", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nst == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nst", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nst' is a nil pointer")
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	nst.isValid = false
	nst.signState = InvalidNumericSignState

	return nil
}
