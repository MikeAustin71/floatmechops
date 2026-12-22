package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// roundingTypeUtil030 provides internal state-update utilities
// for RoundingType objects.
type roundingTypeUtil030 struct{}

// setDefaultRoundingType resets the incoming RoundingType
// object to a valid state with its encapsulated rounding mode
// set to ToNearestEvenVal.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.  A
// nil input object is also rejected with an error.
//
// # Input Parameters
//
// rt *RoundingType
// Pointer to the RoundingType object being reset to the
// default state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (rtUtil30 *roundingTypeUtil030) setDefaultRoundingType(
	rt *RoundingType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0003000.go",
		"roundingTypeUtil030",
		"setDefaultRoundingType()")

	if rtUtil30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"rtUtil30", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if rt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'rt' is a nil pointer")
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	rt.isValid = true
	rt.roundingState = ToNearestEvenVal

	return nil
}
