package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// leadingNumericSignTypeUtil020 provides internal validation
// and construction utilities for [LeadingNumericSignType]
// objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type leadingNumericSignTypeUtil020 struct{}

// newLeadingNumericSignTypeFromState creates and returns a
// pointer to a newly allocated [LeadingNumericSignType] object
// whose sign state is initialized from the incoming enumerated
// [LeadingNumericSignState] constant.
//
// If the incoming sign state constant is
// [InvalidLeadingNumericSignState], the returned object is
// placed in an invalid state.  Otherwise, the returned object
// is placed in a valid state with the incoming sign state
// value.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// signState LeadingNumericSignState
// The enumerated sign state constant used to initialize the
// sign state of the returned LeadingNumericSignType object.
//
// # Return Parameters
//
// *LeadingNumericSignType
// Pointer to a newly allocated [LeadingNumericSignType] object
// initialized from the incoming sign state constant.  If the
// pointer receiver is nil, this return parameter is nil.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (lnstUtil20 *leadingNumericSignTypeUtil020) newLeadingNumericSignTypeFromState(
	signState LeadingNumericSignState) (*LeadingNumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0002000.go",
		"leadingNumericSignTypeUtil020",
		"newLeadingNumericSignTypeFromState()")

	if lnstUtil20 == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"lnstUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newLeadingNumericSignType := new(LeadingNumericSignType)

	newLeadingNumericSignType.isValid = true
	newLeadingNumericSignType.signState = signState

	if signState == InvalidLeadingNumericSignState {
		newLeadingNumericSignType.isValid = false
	}

	return newLeadingNumericSignType, nil
}

// isValidOnErrorLeadingNumericSignType performs validation tests
// on a single [LeadingNumericSignType] object passed as input
// parameter lnst.
//
// The object is judged 'valid' when its 'isValid' flag is set to
// 'true' and its encapsulated sign state matches one of the four
// valid enumerated leading sign states: [LeadingMinusSign],
// [LeadingPlusSign], [ImpliedPlusSign] or
// [LeadingTrailingParenSigns].
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// lnst *LeadingNumericSignType
// A pointer to a [LeadingNumericSignType] object.  This object
// will be subjected to testing to determine if it is valid or
// invalid.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// bool
// If input parameter 'lnst' evaluates as a valid
// [LeadingNumericSignType] object, a boolean value of 'true' is
// returned.  Otherwise, a value of 'false' is returned.
//
// error
// If input parameter 'lnst' evaluates as a valid object, the
// error return will be set to nil.  If 'lnst' is invalid, this
// returned error object will contain an error message describing
// the defect.
func (lnstUtil20 *leadingNumericSignTypeUtil020) isValidOnErrorLeadingNumericSignType(
	lnst *LeadingNumericSignType) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0002000.go",
		"leadingNumericSignTypeUtil020",
		"isValidOnErrorLeadingNumericSignType()")

	if lnstUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"lnstUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if lnst == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'lnst' is a nil pointer")
	}

	if lnst.isValid == false {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"lnst.isValid == false", "", "", "",
			"'isValid' flag signals invalid LeadingNumericSignType object",
			"Error: LeadingNumericSignType object is judged 'invalid'.\n"+
				"Re-initialize this LeadingNumericSignType object.")
	}

	switch lnst.signState {

	case LeadingMinusSign,
		LeadingPlusSign,
		ImpliedPlusSign,
		LeadingTrailingParenSigns:

		return true, nil
	}

	return false, errGenericCfg.GetErrorNativeToFunction(
		"lnst.signState", "", "", "",
		"LeadingNumericSignType sign state does not match any "+
			"valid enumerated leading sign state",
		"Error: LeadingNumericSignType sign state is invalid.\n"+
			"Set the sign state to a valid leading sign state.")
}
