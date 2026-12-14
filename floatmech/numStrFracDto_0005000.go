package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type numStrFracDtoUtil050 struct{}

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
	nsFracDto.numericSign.SetPositive()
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
