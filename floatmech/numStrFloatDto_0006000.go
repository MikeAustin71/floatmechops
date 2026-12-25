package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFloatUtil060 provides internal state-reset utilities for
// NumStrFloatDto objects.
type numStrFloatUtil060 struct{}

// setInvalid resets the host NumStrFloatDto object to a fully
// invalid, empty state.
//
// # Input Parameters
//
// nsFloat *NumStrFloatDto
// Pointer to the NumStrFloatDto object which will be placed into
// an invalid state.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the target object is a nil
// pointer.
func (nsfDtoU60 *numStrFloatUtil060) setInvalid(nsFloat *NumStrFloatDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0006000.go",
		"numStrFloatUtil060",
		"setInvalid()")

	if nsfDtoU60 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"numStrFloatUtil060", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFloat' is a nil pointer")
	}

	nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()

	nsFloat.isValid = false
	nsFloat.numType = new(NumericValueType).NewNumericValueType()
	nsFloat.numType.SetInvalidNumericValueType()
	nsFloat.numericSign = new(NumericSignType).NewNumericSignType()
	nsFloat.numericSign.SetInvalidNumericSign()
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false

	return nil
}
