package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numStrFracDtoUtil050 provides internal zero-value initialization
// utilities for NumStrFracDto objects.
type numStrFracDtoUtil050 struct{}

// setValidZeroNumStrFracDto resets the incoming NumStrFracDto
// object to a valid zero state.
//
// The incoming object's 'isValid' and 'isPopulated' flags are set
// to 'true'; the value flags report a zero value; the numeric type
// is set to fraction part; the numeric sign is set to positive;
// all sign flags are cleared; the 'fracDigitsAbsValueRunes' slice
// is reinitialized to a single '0' digit; and the
// 'decimalSeparatorRunes' slice is reinitialized to a single '.'
// separator character.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.  A nil input
// object passed as parameter nsFracDto is also rejected with an
// error.
//
// # Input Parameters
//
// nsFracDto *NumStrFracDto
// Pointer to the NumStrFracDto object to be placed into a
// valid zero state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nsiUtil50 *numStrFracDtoUtil050) setValidZeroNumStrFracDto(nsFracDto *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0005000.go",
		"numStrFracDtoUtil050",
		"setValidZeroNumStrFracDto()")

	if nsiUtil50 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil50", "", "", "",
			"Invalid method pointer receiver",
			"Error: 'nsiUtil50' Pointer receiver is 'nil'")
	}

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' is a nil pointer")
	}

	nsFracDto.isValid = true
	nsFracDto.isPopulated = true
	nsFracDto.valueIsZero = true
	nsFracDto.valueIsPlusOne = false
	nsFracDto.valueIsMinusOne = false
	nsFracDto.numType = new(NumericValueType)
	nsFracDto.numType.SetFractionPart()
	nsFracDto.numericSign = new(NumericSignType)
	nsFracDto.numericSign.SetPositiveSign()
	nsFracDto.hasLeadingMinusSign = false
	nsFracDto.hasLeadingParenSign = false
	nsFracDto.hasTrailingParenSign = false
	nsFracDto.hasLeadingPlusSign = false
	nsFracDto.fracDigitsAbsValueRunes = make([]rune, 1)
	nsFracDto.fracDigitsAbsValueRunes[0] = '0'
	nsFracDto.numFractionalDigits = 0
	nsFracDto.decimalSeparatorRunes = make([]rune, 1)
	nsFracDto.decimalSeparatorRunes[0] = '.'

	return nil
}
