package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// roundingTypeUtil040 provides internal invalidation utilities
// for RoundingType objects.
type roundingTypeUtil040 struct{}

// setInvalidRoundingType resets the incoming RoundingType
// object to an invalid state by clearing its member variable
// values.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.  A
// nil input object is also rejected with an error.
//
// # Input Parameters
//
// rt *RoundingType
// Pointer to the RoundingType object being reset to the
// invalid state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (rtUtil40 *roundingTypeUtil040) setInvalidRoundingType(
	rt *RoundingType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0004000.go",
		"roundingTypeUtil040",
		"setInvalidRoundingType()")

	if rtUtil40 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"rtUtil40", "", "", "",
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

	rt.isValid = false
	rt.roundingState = InvalidRoundingTypeState

	return nil
}
