package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type numStrFracDtoUtil060 struct{}

func (nsfUtil60 *numStrFracDtoUtil060) cloneInto(source *NumStrFracDto, dest *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0006000.go",
		"numStrFracDtoUtil060",
		"cloneInto()")

	if nsfUtil60 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsfUtil60", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if source == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source == nil", "", "", "",
			"Invalid method input parameter 'source'",
			"Error: Input parameter 'source' is a nil pointer")
	}

	if dest == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"dest == nil", "", "", "",
			"Invalid method input parameter 'dest'",
			"Error: Input parameter 'dest' is a nil pointer")
	}

	var err error
	var isValid bool

	isValid, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(source)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {

		err = errors.New("numStrFracDtoUtil020.isValidNumStrFracDto(source)\n" +
			"return 'false'")

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"isValidNumStrFracDto(source) == 'false'",
			"Error: 'source' is not a valid numStrFracDto ",
			err)

	}

	dest.isValid = source.isValid
	dest.isPopulated = source.isPopulated
	dest.valueIsZero = source.valueIsZero
	dest.valueIsPlusOne = source.valueIsPlusOne
	dest.valueIsMinusOne = source.valueIsMinusOne

	dest.numType = source.numType.Clone()
	dest.numericSign = source.numericSign.Clone()
	dest.hasLeadingMinusSign = source.hasLeadingMinusSign
	dest.hasLeadingParenSign = source.hasLeadingParenSign
	dest.hasTrailingParenSign = source.hasTrailingParenSign
	dest.hasLeadingPlusSign = source.hasLeadingPlusSign
	lenSrcFracDigitRunes := len(source.fracDigitsAbsValueRunes)
	dest.fracDigitsAbsValueRunes = make([]rune, lenSrcFracDigitRunes)
	for i := range lenSrcFracDigitRunes {

		dest.fracDigitsAbsValueRunes[i] = source.fracDigitsAbsValueRunes[i]
	}

	dest.numFractionalDigits = source.numFractionalDigits

	lenSrcDecSepRunes := len(source.decimalSeparatorRunes)

	dest.decimalSeparatorRunes = make([]rune, lenSrcDecSepRunes)

	for i := range lenSrcDecSepRunes {
		dest.decimalSeparatorRunes[i] = source.decimalSeparatorRunes[i]
	}

	return nil
}
