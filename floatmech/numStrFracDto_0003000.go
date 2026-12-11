package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil030 provides internal state-reset utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil030 struct{}

// setInvalid resets the incoming NumStrFracDto object to an invalid
// state by clearing all of its member variable values.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.  A nil input
// object passed as parameter nsIntDto is also rejected with an
// error.
//
// Input Parameters
// ----------------
//
// nsIntDto *NumStrFracDto
// Pointer to the NumStrFracDto object to be placed into an
// invalid state.  This parameter must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nsiUtil30 *numStrFracDtoUtil030) setInvalid(nsIntDto *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0003000.go",
		"numStrFracDtoUtil030",
		"setInvalid()")

	if nsiUtil30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil30", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' is a nil pointer")
	}

	nsIntDto.isValid = false
	nsIntDto.isPopulated = false
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType = new(NumericValueType)
	nsIntDto.numType.SetInvalid()
	nsIntDto.numericSign = new(NumericSignType)
	nsIntDto.numericSign.SetInvalid()
	nsIntDto.hasLeadingMinusSign = false
	nsIntDto.hasLeadingParenSign = false
	nsIntDto.hasTrailingParenSign = false
	nsIntDto.hasLeadingPlusSign = false
	nsIntDto.fracDigitsAbsValueRunes = make([]rune, 0)
	nsIntDto.numFractionalDigits = 0
	nsIntDto.decimalSeparatorRunes = make([]rune, 1)
	nsIntDto.decimalSeparatorRunes[0] = '.'

	return nil
}
