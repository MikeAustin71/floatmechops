package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// leadingNumericSignTypeUtil030 provides internal state-update
// utilities for [LeadingNumericSignType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type leadingNumericSignTypeUtil030 struct{}

// setDefaultLeadingNumericSignType resets the incoming
// [LeadingNumericSignType] object to a valid state with its
// encapsulated sign state set to [LeadingMinusSign].
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.  A nil
// input object is also rejected with an error.
//
// # Input Parameters
//
// lnst *LeadingNumericSignType
// Pointer to the [LeadingNumericSignType] object being reset to
// the default state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (lnstUtil30 *leadingNumericSignTypeUtil030) setDefaultLeadingNumericSignType(
	lnst *LeadingNumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0003000.go",
		"leadingNumericSignTypeUtil030",
		"setDefaultLeadingNumericSignType()")

	if lnstUtil30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lnstUtil30", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if lnst == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'lnst' is a nil pointer")
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	lnst.isValid = true
	lnst.signState = LeadingMinusSign

	return nil
}
