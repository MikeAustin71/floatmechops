package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// leadingNumericSignTypeUtil060 provides internal deep-copy
// utilities for [LeadingNumericSignType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type leadingNumericSignTypeUtil060 struct{}

// cloneInto deep-copies the validated member variable values of
// the source [LeadingNumericSignType] object into the
// destination [LeadingNumericSignType] object.
//
// The source object is re-validated before the copy proceeds.
// The copy is a plain value copy of the 'isValid' and 'signState'
// member variables so the destination object never shares memory
// with the source object.  The destination object's
// [orderedFloatMechMutex] is intentionally left unlocked and
// untouched so the returned clone is freely usable by its new
// owner.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// source *LeadingNumericSignType
// Pointer to the [LeadingNumericSignType] object whose member
// variable values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid object.
//
// dest *LeadingNumericSignType
// Pointer to the destination [LeadingNumericSignType] object
// receiving the source object's member variable values.  This
// parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the source object fails validation.
func (lnstUtil60 *leadingNumericSignTypeUtil060) cloneInto(
	source *LeadingNumericSignType, dest *LeadingNumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0006000.go",
		"leadingNumericSignTypeUtil060",
		"cloneInto()")

	if lnstUtil60 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lnstUtil60", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if source == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source", "", "", "",
			"Invalid method input parameter 'source'",
			"Error: Input parameter 'source' is a nil pointer")
	}

	if dest == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"dest", "", "", "",
			"Invalid method input parameter 'dest'",
			"Error: Input parameter 'dest' is a nil pointer")
	}

	isValid, err := new(leadingNumericSignTypeUtil020).
		isValidOnErrorLeadingNumericSignType(source)

	if err != nil || !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"leadingNumericSignTypeUtil020",
			"isValidOnErrorLeadingNumericSignType(source)",
			"Input parameter 'source' failed validation tests",
			"Error: 'source' is an invalid LeadingNumericSignType object",
			err)
	}

	dest.isValid = source.isValid
	dest.signState = source.signState

	return nil
}
