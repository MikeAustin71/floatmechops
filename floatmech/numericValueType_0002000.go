package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericValueTypeUtil020 provides internal validation and
// conversion utilities for NumericValueType objects.
type numericValueTypeUtil020 struct{}

// newNumericValueTypeFromState creates and returns a pointer to
// a newly allocated NumericValueType object whose value type is
// initialized from the incoming enumerated
// [NumericValueTypeState] constant.
//
// If the incoming value type constant is
// [InvalidNumericValueTypeState], the returned object is placed
// in an invalid state.  Otherwise, the returned object is placed
// in a valid state with the incoming value type value.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// valueType NumericValueTypeState
// The enumerated value type constant used to initialize the value
// type of the returned NumericValueType object.
//
// # Return Parameters
//
// *NumericValueType
// Pointer to a newly allocated NumericValueType object
// initialized from the incoming value type constant.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (nvtUtil20 *numericValueTypeUtil020) newNumericValueTypeFromState(
	valueType NumericValueTypeState) (*NumericValueType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0002000.go",
		"numericValueTypeUtil020",
		"newNumericValueTypeFromState()")

	if nvtUtil20 == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"nvtUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newNumericValueType := new(NumericValueType)

	newNumericValueType.isValid = true
	newNumericValueType.valueType = valueType

	if valueType == InvalidNumericValueTypeState {
		newNumericValueType.isValid = false
	}

	return newNumericValueType, nil
}

// isValidOnErrorNumericValueType performs validation tests on a
// single NumericValueType object passed as input parameter nvt.
//
// The object is judged 'valid' when its 'isValid' flag is set
// to 'true' and its encapsulated value type matches one of the
// four valid enumerated value types: IntegerValueState,
// FloatingPointValueState, FractionPartValueState or
// ScientificNotationValueState.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nvt *NumericValueType
// A pointer to a NumericValueType object.  This object will be
// subjected to testing to determine if it is valid or invalid.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// bool
// If input parameter 'nvt' evaluates as a valid
// NumericValueType object, a boolean value of 'true' is
// returned.  Otherwise, a value of 'false' is returned.
//
// error
// If input parameter 'nvt' evaluates as a valid object, the
// error return will be set to nil.  If 'nvt' is invalid, this
// returned error object will contain an error message
// describing the defect.
func (nvtUtil20 *numericValueTypeUtil020) isValidOnErrorNumericValueType(
	nvt *NumericValueType) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0002000.go",
		"numericValueTypeUtil020",
		"isValidOnErrorNumericValueType()")

	if nvtUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nvtUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nvt == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nvt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nvt' is a nil pointer")
	}

	if nvt.isValid == false {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nvt.isValid == false", "", "", "",
			"'isValid' flag signals invalid NumericValueType object",
			"Error: NumericValueType object is judged 'invalid'.\n"+
				"Re-initialize this NumericValueType object.")
	}

	switch nvt.valueType {

	case IntegerValueState,
		FloatingPointValueState,
		FractionPartValueState,
		ScientificNotationValueState:

		return true, nil
	}

	return false, errGenericCfg.GetErrorNativeToFunction(
		"nvt.valueType", "", "", "",
		"NumericValueType value type does not match any "+
			"valid enumerated value type",
		"Error: NumericValueType value type is invalid.\n"+
			"Set the value type to a valid value type.")
}
