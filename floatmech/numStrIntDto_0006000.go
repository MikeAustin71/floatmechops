package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type numStrIntDtoUtil060 struct{}

// setEmptyAndInvalid receives an instance of NumStrIntDto and sets
// all the internal values to their default or zero settings.
//
// Note that when returned, input parameter nsIntDto.isValid is set
// to 'false'.
//
// Input Parameters
// ----------------
//
// nsIntDto *NumStrIntDto
// Pointer to an instance of NumStrIntDto. Upon method completion,
// this instance of NumStrIntDto is set to an empty and invalid state.
// The internal rune array, nsIntDto.intDigitsAbsValueRunes, will be
// set to a zero length run array.
func (nsiDU060 *numStrIntDtoUtil060) setEmptyAndInvalid(nsIntDto *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0006000.go",
		"numStrIntDtoUtil060",
		"setEmptyAndValid()")

	if nsiDU060 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDU060", "", "", "",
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
	nsIntDto.isPopulated = false // false = Is Empty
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
	nsIntDto.hasLeadingTrailingParenSigns = false
	nsIntDto.hasLeadingPlusSign = false
	nsIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	nsIntDto.numIntegerDigits = 0
	nsIntDto.thousandsSeparatorRunes = make([]rune, 1)
	nsIntDto.thousandsSeparatorRunes[0] = ','

	return nil
}
