package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericSignTypeUtil060 provides internal deep-copy utilities
// for [NumericSignType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type numericSignTypeUtil060 struct{}

// cloneInto deep-copies the validated member variable values of
// the source [NumericSignType] object into the destination
// [NumericSignType] object.
//
// The source object is re-validated before the copy proceeds.
// The copy is a plain value copy of the 'isValid' and
// 'signState' member variables so the destination object never
// shares memory with the source object.  The destination
// object's [orderedFloatMechMutex] is intentionally left
// unlocked and untouched so the returned clone is freely usable
// by its new owner.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// source *NumericSignType
// Pointer to the [NumericSignType] object whose member variable
// values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid object.
//
// dest *NumericSignType
// Pointer to the destination [NumericSignType] object receiving
// the source object's member variable values.  This parameter
// must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the source object fails validation.
func (nstUtil60 *numericSignTypeUtil060) cloneInto(
	source *NumericSignType, dest *NumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0006000.go",
		"numericSignTypeUtil060",
		"cloneInto()")

	if nstUtil60 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil60", "", "", "",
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

	isValid, err := new(numericSignTypeUtil020).
		isValidOnErrorNumericSignType(source)

	if err != nil || !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numericSignTypeUtil020",
			"isValidOnErrorNumericSignType(source)",
			"Input parameter 'source' failed validation tests",
			"Error: 'source' is an invalid NumericSignType object",
			err)
	}

	dest.isValid = source.isValid
	dest.signState = source.signState

	return nil
}
