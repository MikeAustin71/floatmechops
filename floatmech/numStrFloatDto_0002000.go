package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFloatUtil020 provides internal normalization utilities for
// raw floating point number strings.
type numStrFloatUtil020 struct{}

func (nsfU20 *numStrFloatUtil020) getAbsValueFractionRunes(
	nsFloatDto *NumStrFloatDto,
	nsFloatDtoDescription string) (
	absFracRunes []rune,
	decimalSeparatorRunes []rune,
	err error) {

	if nsFloatDtoDescription == "" {

		nsFloatDtoDescription = "nsFloatDto"

	}

	absFracRunes = make([]rune, 0)
	decimalSeparatorRunes = make([]rune, 0)
	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0002000.go",
		"numStrFloatUtil020",
		"normalizeRawNumStrWithReqFracDigits()")

	if nsfU20 == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"numStrFloatUtil020", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsfU20' is 'nil'")

		return absFracRunes, decimalSeparatorRunes, err
	}

	if nsFloatDto == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			nsFloatDtoDescription, "", "", "",
			"nsFloatDto == nil",
			"Error: Input parameter \n"+
				nsFloatDtoDescription+"\n"+
				"is a 'nil' pointer")

		return absFracRunes, decimalSeparatorRunes, err
	}

	var err2 error
	var isValid bool

	isValid, err2 = new(numStrFloatUtil040).
		isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			nsFloatDtoDescription+" validation error",
			"Input parameter\n"+
				nsFloatDtoDescription+"\n"+
				"is invalid",
			err2)

		return absFracRunes, decimalSeparatorRunes, err
	}

	if !isValid {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto() == 'false'",
			"Input parameter\n"+
				nsFloatDtoDescription+"\n"+
				"is invalid",
			errors.New("isValidOnErrorNumStrFloatDto(nsFloatDto)\n"+
				"returned isValid == false"))

		return absFracRunes, decimalSeparatorRunes, err
	}

	lenActualFracRunes := len(nsFloatDto.fracElement.fracDigitsAbsValueRunes)

	absFracRunes = make([]rune, lenActualFracRunes)

	for i := range lenActualFracRunes {
		absFracRunes[i] = nsFloatDto.fracElement.fracDigitsAbsValueRunes[i]
	}

	lenDecimalSepRunes := len(nsFloatDto.fracElement.decimalSeparatorRunes)

	decimalSeparatorRunes = make([]rune, lenDecimalSepRunes)

	for i := range lenDecimalSepRunes {
		decimalSeparatorRunes[i] = nsFloatDto.fracElement.decimalSeparatorRunes[i]
	}

	err = nil

	return absFracRunes, decimalSeparatorRunes, err
}

func (nsfU20 *numStrFloatUtil020) getAbsValueIntegerRunes(
	nsFloatDto *NumStrFloatDto,
	nsFloatDtoDescription string) (
	absValueIntRunes []rune,
	thousandsSeparatorRunes []rune,
	err error) {

	if nsFloatDtoDescription == "" {

		nsFloatDtoDescription = "nsFloatDto"

	}

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0002000.go",
		"numStrFloatUtil020",
		"normalizeRawNumStrWithReqFracDigits()")

	absValueIntRunes = make([]rune, 0)
	thousandsSeparatorRunes = make([]rune, 0)
	err = nil

	if nsfU20 == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"numStrFloatUtil020", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsfU20' is 'nil'")

		return absValueIntRunes, thousandsSeparatorRunes, err
	}

	if nsFloatDto == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloatDto", "", "", "",
			"nsFloatDto == nil",
			"Error: Input parameter 'nsFloatDto' is a 'nil' pointer")

		return absValueIntRunes, thousandsSeparatorRunes, err
	}

	var err2 error
	var isValid bool

	isValid, err2 = new(numStrFloatUtil040).
		isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			nsFloatDtoDescription+" validation error",
			"Input parameter\n"+
				nsFloatDtoDescription+"\n"+
				"is invalid",
			err2)

		return absValueIntRunes, thousandsSeparatorRunes, err
	}

	if !isValid {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto() == 'false'",
			"Input parameter\n"+
				nsFloatDtoDescription+"\n"+
				"is invalid",
			errors.New("isValidOnErrorNumStrFloatDto(nsFloatDto)\n"+
				"returned isValid == false"))

		return absValueIntRunes, thousandsSeparatorRunes, err
	}

	lenActualIntRunes := len(nsFloatDto.intElement.intDigitsAbsValueRunes)

	absValueIntRunes = make([]rune, lenActualIntRunes)

	for i := range lenActualIntRunes {
		absValueIntRunes[i] = nsFloatDto.intElement.intDigitsAbsValueRunes[i]
	}

	lenThousandsSepRunes := len(nsFloatDto.intElement.thousandsSeparatorRunes)

	thousandsSeparatorRunes = make([]rune, lenThousandsSepRunes)

	for i := range lenThousandsSepRunes {
		thousandsSeparatorRunes[i] = nsFloatDto.fracElement.decimalSeparatorRunes[i]
	}

	err = nil

	return absValueIntRunes, thousandsSeparatorRunes, err
}

// normalizeRawNumStrWithReqFracDigits normalizes a raw floating
// point number string, ensuring the fractional component contains
// at least the required number of fractional digits.
//
// # Input Parameters
//
// rawNumStr string
// The raw floating point number string to normalize.
//
// decimalSeparatorStr string
// The decimal separator character sequence used to split
// 'rawNumStr' into its integer and fractional components.
//
// requiredFracDigits uint
// The minimum number of fractional digits required in the
// normalized output.
//
// # Return Parameters
//
// normalizedNumStr string
// The normalized, absolute-value number string.
//
// numSign *NumericSignType
// The numeric sign of the normalized value.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if any input parameter is invalid,
// or if a subordinate operation fails.
func (nsfU20 *numStrFloatUtil020) normalizeRawNumStrWithReqFracDigits(
	rawNumStr string,
	decimalSeparatorStr string,
	thousandsSeparatorStr string,
	requiredFracDigits uint) (normalizedNumStr string, numSign *NumericSignType, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0002000.go",
		"numStrFloatUtil020",
		"normalizeRawNumStrWithReqFracDigits()")

	if nsfU20 == nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nsfU20", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver 'nsfU20' is 'nil'")
	}

	if len(rawNumStr) == 0 {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorInputParameterOutOfRange(
				"rawNumStr", "", "", "",
				"Invalid method input parameter",
				"Error: Input parameter 'rawNumStr' is an empty string")
	}

	if len(decimalSeparatorStr) == 0 {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorInputParameterOutOfRange(
				"decimalSeparatorStr", "", "", "",
				"Invalid method input parameter",
				"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	numStrFloat := new(NumStrFloatDto).NewNumStrFloatDto()

	err = new(numStrFloatUtil030).setNumStrFloat(numStrFloat, rawNumStr, decimalSeparatorStr, thousandsSeparatorStr)

	if err != nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil030",
				"setNumStrFloat()",
				"",
				"",
				err)
	}

	numFracDigits, err := numStrFloat.GetNumFractionalDigits()

	if err != nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorFromFunctionCall(
				"NumStrFloatDto",
				"GetNumFractionalDigits()",
				"",
				"",
				err)
	}

	if requiredFracDigits > numFracDigits {

		deltaFracDigits := requiredFracDigits - numFracDigits

		err = numStrFloat.ExtendFracDigitsWithZero(deltaFracDigits)

		if err != nil {
			return "",
				new(NumericSignType),
				errGenericCfg.GetErrorFromFunctionCall(
					"NumStrFloatDto",
					"ExtendFracDigitsWithZero()",
					"",
					"",
					err)
		}
	}

	normalizedNumStr, err = numStrFloat.GetAbsValFloatNumStr()

	if err != nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorFromFunctionCall(
				"NumStrFloatDto",
				"GetAbsValFloatNumStr()",
				"",
				"",
				err)
	}

	numSign = numStrFloat.numericSign.CloneNoError()

	return normalizedNumStr, numSign, nil
}
