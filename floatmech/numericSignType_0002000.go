package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericSignTypeUtil020 provides internal validation and
// conversion utilities for NumericSignType objects.
type numericSignTypeUtil020 struct{}

// newNumericSignTypeFromState creates and returns a pointer to
// a newly allocated NumericSignType object whose sign state is
// initialized from the incoming enumerated
// [NumericSignState] constant.
//
// If the incoming sign state constant is
// [InvalidNumericSignState], the returned object is placed in
// an invalid state.  Otherwise, the returned object is placed
// in a valid state with the incoming sign state value.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// signState NumericSignState
// The enumerated sign state constant used to initialize the
// sign state of the returned NumericSignType object.
//
// # Return Parameters
//
// *NumericSignType
// Pointer to a newly allocated NumericSignType object
// initialized from the incoming sign state constant.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (nstUtil20 *numericSignTypeUtil020) newNumericSignTypeFromState(
	signState NumericSignState) (*NumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0002000.go",
		"numericSignTypeUtil020",
		"newNumericSignTypeFromState()")

	if nstUtil20 == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newNumericSignType := new(NumericSignType)

	newNumericSignType.isValid = true
	newNumericSignType.signState = signState

	if signState == InvalidNumericSignState {
		newNumericSignType.isValid = false
	}

	return newNumericSignType, nil
}

// isValidOnErrorNumericSignType performs validation tests on a
// single NumericSignType object passed as input parameter nst.
//
// The object is judged 'valid' when its 'isValid' flag is set
// to 'true' and its encapsulated sign state matches one of the
// two valid enumerated sign states: NegativeSign or
// PositiveSign.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nst *NumericSignType
// A pointer to a NumericSignType object.  This object will be
// subjected to testing to determine if it is valid or invalid.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// bool
// If input parameter 'nst' evaluates as a valid
// NumericSignType object, a boolean value of 'true' is
// returned.  Otherwise, a value of 'false' is returned.
//
// error
// If input parameter 'nst' evaluates as a valid object, the
// error return will be set to nil.  If 'nst' is invalid, this
// returned error object will contain an error message
// describing the defect.
func (nstUtil20 *numericSignTypeUtil020) isValidOnErrorNumericSignType(
	nst *NumericSignType) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0002000.go",
		"numericSignTypeUtil020",
		"isValidOnErrorNumericSignType()")

	if nstUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nst == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nst", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nst' is a nil pointer")
	}

	if nst.isValid == false {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nst.isValid == false", "", "", "",
			"'isValid' flag signals invalid NumericSignType object",
			"Error: NumericSignType object is judged 'invalid'.\n"+
				"Re-initialize this NumericSignType object.")
	}

	switch nst.signState {

	case NegativeSign,
		PositiveSign:

		return true, nil
	}

	return false, errGenericCfg.GetErrorNativeToFunction(
		"nst.signState", "", "", "",
		"NumericSignType sign state does not match any "+
			"valid enumerated sign state",
		"Error: NumericSignType sign state is invalid.\n"+
			"Set the sign state to a valid sign state.")
}
