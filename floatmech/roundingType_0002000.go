package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// roundingTypeUtil020 provides internal validation and
// conversion utilities for RoundingType objects.
type roundingTypeUtil020 struct{}

// newRoundingTypeFromState creates and returns a pointer to a
// newly allocated RoundingType object whose rounding mode is
// initialized from the incoming enumerated
// [RoundingTypeState] constant.
//
// If the incoming rounding mode constant is
// [InvalidRoundingTypeState], the returned object is placed in
// an invalid state.  Otherwise, the returned object is placed
// in a valid state with the incoming rounding mode value.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// roundingState RoundingTypeState
// The enumerated rounding mode constant used to initialize the
// rounding mode of the returned RoundingType object.
//
// # Return Parameters
//
// *RoundingType
// Pointer to a newly allocated RoundingType object initialized
// from the incoming rounding mode constant.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (rtUtil20 *roundingTypeUtil020) newRoundingTypeFromState(
	roundingState RoundingTypeState) (*RoundingType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0002000.go",
		"roundingTypeUtil020",
		"newRoundingTypeFromState()")

	if rtUtil20 == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"rtUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newRoundingType := new(RoundingType)

	newRoundingType.isValid = true
	newRoundingType.roundingState = roundingState

	if roundingState == InvalidRoundingTypeState {
		newRoundingType.isValid = false
	}

	return newRoundingType, nil
}

// isValidOnErrorRoundingType performs validation tests on a
// single RoundingType object passed as input parameter rt.
//
// The object is judged 'valid' when its 'isValid' flag is set
// to 'true' and its encapsulated rounding mode matches one of
// the six supported rounding modes: ToNearestEvenVal,
// ToNearestAwayVal, ToZeroVal, AwayFromZeroVal,
// ToNegativeInfVal or ToPositiveInfVal.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// rt *RoundingType
// A pointer to a RoundingType object.  This object will be
// subjected to testing to determine if it is valid or invalid.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// bool
// If input parameter 'rt' evaluates as a valid RoundingType
// object, a boolean value of 'true' is returned.  Otherwise, a
// value of 'false' is returned.
//
// error
// If input parameter 'rt' evaluates as a valid object, the
// error return will be set to nil.  If 'rt' is invalid, this
// returned error object will contain an error message
// describing the defect.
func (rtUtil20 *roundingTypeUtil020) isValidOnErrorRoundingType(
	rt *RoundingType) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0002000.go",
		"roundingTypeUtil020",
		"isValidOnErrorRoundingType()")

	if rtUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"rtUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if rt == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'rt' is a nil pointer")
	}

	if rt.isValid == false {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"rt.isValid == false", "", "", "",
			"'isValid' flag signals invalid RoundingType object",
			"Error: RoundingType object is judged 'invalid'.\n"+
				"Re-initialize this RoundingType object.")
	}

	switch rt.roundingState {

	case ToNearestEvenVal,
		ToNearestAwayVal,
		ToZeroVal,
		AwayFromZeroVal,
		ToNegativeInfVal,
		ToPositiveInfVal:

		return true, nil
	}

	return false, errGenericCfg.GetErrorNativeToFunction(
		"rt.roundingState", "", "", "",
		"RoundingType rounding mode does not match any "+
			"supported enumerated rounding mode",
		"Error: RoundingType object holds an unrecognized "+
			"rounding mode.\nSet the rounding mode to a valid "+
			"rounding mode.")
}
