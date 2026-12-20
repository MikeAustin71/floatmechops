package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericSignTypeUtil030 provides internal state-update
// utilities for NumericSignType objects.
type numericSignTypeUtil030 struct{}

// setDefaultNumericSignType resets the incoming NumericSignType
// object to a valid state with its encapsulated sign state set
// to PositiveSign.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.  A
// nil input object is also rejected with an error.
//
// # Input Parameters
//
// nst *NumericSignType
// Pointer to the NumericSignType object being reset to the
// default state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nstUtil30 *numericSignTypeUtil030) setDefaultNumericSignType(
	nst *NumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0003000.go",
		"numericSignTypeUtil030",
		"setDefaultNumericSignType()")

	if nstUtil30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil30", "", "", "",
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

	nst.isValid = true
	nst.signState = PositiveSign

	return nil
}
