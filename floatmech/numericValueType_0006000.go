package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numericValueTypeUtil060 provides internal deep-copy utilities
// for [NumericValueType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type numericValueTypeUtil060 struct{}

// cloneInto deep-copies the validated member variable values of
// the source [NumericValueType] object into the destination
// [NumericValueType] object.
//
// The source object is re-validated before the copy proceeds.
// The copy is a plain value copy of the 'isValid' and
// 'valueType' member variables so the destination object never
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
// source *NumericValueType
// Pointer to the [NumericValueType] object whose member variable
// values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid object.
//
// dest *NumericValueType
// Pointer to the destination [NumericValueType] object receiving
// the source object's member variable values.  This parameter
// must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the source object fails validation.
func (nvtUtil60 *numericValueTypeUtil060) cloneInto(
	source *NumericValueType, dest *NumericValueType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0006000.go",
		"numericValueTypeUtil060",
		"cloneInto()")

	if nvtUtil60 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nvtUtil60", "", "", "",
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

	isValid, err := new(numericValueTypeUtil020).
		isValidOnErrorNumericValueType(source)

	if err != nil || !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numericValueTypeUtil020",
			"isValidOnErrorNumericValueType(source)",
			"Input parameter 'source' failed validation tests",
			"Error: 'source' is an invalid NumericValueType object",
			err)
	}

	dest.isValid = source.isValid
	dest.valueType = source.valueType

	return nil
}
