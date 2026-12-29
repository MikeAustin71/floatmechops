package floatmech

import (
	"errors"
	"fmt"
	"strings"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFloatUtil030 provides internal state-population utilities
// for NumStrFloatDto objects.
type numStrFloatUtil030 struct{}

// setNumStrFloat resets the host NumStrFloatDto object and then
// parses the provided base number string, populating the host's
// 'intElement' (NumStrIntDto) and 'fracElement' (NumStrFracDto)
// member objects from the two components of 'baseStr'.
//
// # Input Parameters
//
// nsFloat *NumStrFloatDto
// Pointer to the host NumStrFloatDto object which will receive
// the parsed values.
//
// baseStr string
// The base number string to parse.  This parameter must be a
// non-empty string.
//
// decimalSeparatorStr string
// The decimal separator character sequence used to split
// 'baseStr' into its integer and fractional components.  This
// parameter must be a non-empty string.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if any input parameter is invalid,
// or if the post-parse validation of the host fails.
func (nsfU30 *numStrFloatUtil030) setNumStrFloat(
	nsFloat *NumStrFloatDto, baseStr string, decimalSeparatorStr string, thousandsSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0003000.go",
		"numStrFloatUtil030",
		"setNumStrFloat()")

	if nsfU30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"numStrFloatUtil030", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFloat' is a nil pointer")
	}

	if len(baseStr) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"baseStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'baseStr' is an empty string")
	}

	if len(decimalSeparatorStr) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	decSepRunes := []rune(decimalSeparatorStr)

	lenDecSepRunes := len(decSepRunes)

	if lenDecSepRunes > maxDecimalSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Decimal separator runes exceeds maximum length",
			fmt.Sprintf("Error: Maximum decimal separator runes length is %d", maxDecimalSeparatorRunes))
	}

	if len(thousandsSeparatorStr) == 0 {

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'thousandsSeparatorStr' is an empty string")

	}

	thousandsSeparatorRunes := []rune(thousandsSeparatorStr)

	lenThousandsSeparatorRunes := len(thousandsSeparatorRunes)

	if lenThousandsSeparatorRunes > maxThousandsSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorStr", "", "", "",
			"Thousands Separator runes exceeds maximum length",
			fmt.Sprintf("Error: Maximum thousands separator runes length is %d",
				maxThousandsSeparatorRunes))
	}

	strComponents := strings.Split(baseStr, decimalSeparatorStr)

	if len(strComponents) != 2 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"baseStr", "", "", "",
			"Invalid method input parameter",
			"Error: 'baseStr' must contain exactly one decimal separator")
	}

	nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()

	nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()

	nsFloat.isValid = false
	nsFloat.numType.SetInvalidNumericValueType()
	nsFloat.numericSign.SetInvalidNumericSign()
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false

	nsFloat.numStrSymbols = new(NumStrNumSymbolDto)

	err := nsFloat.intElement.SetPureIntDigits(strComponents[0], thousandsSeparatorStr)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetPureIntDigits()",
			"Invalid base integer string",
			"",
			err)
	}

	var isValid bool

	isValid, err = nsFloat.intElement.IsValidOnError()

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValidOnError()",
			"Integer element of 'baseStr' is invalid",
			"",
			err)
	}

	if !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValidOnError()",
			"isValid == 'false'",
			"Integer element of 'baseStr' is invalid classified 'invalid'",
			errors.New("nsFloat.intElement is invalid"))
	}

	err = nsFloat.fracElement.SetPureFracDigits(strComponents[1], decimalSeparatorStr)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"SetPureFracDigits()",
			"Invalid base fractional string",
			"",
			err)
	}

	isValid, err = nsFloat.fracElement.IsValidOnError()

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"IsValidOnError()",
			"nsFloat.fracElement is invalid",
			"Fraction part of floating point number string is invalid",
			err)
	}

	if !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"IsValidOnError()",
			"isValid == 'false'",
			"Fraction part of floating point number string is invalid",
			errors.New("nsFloat.fracElement is invalid"))
	}

	nsFloat.isValid = true

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.intElement.validNumStrSymbols.hasLeadingMinusSign ||
		(nsFloat.intElement.rawNumStrSymbols.hasLeadingParenSign &&
			nsFloat.fracElement.rawNumStrSymbols.hasTrailingParenSign) {

		nsFloat.numericSign.SetNegativeSign()

	} else {

		nsFloat.numericSign.SetPositiveSign()

	}

	if nsFloat.intElement.valueIsZero && nsFloat.fracElement.valueIsZero {
		nsFloat.valueIsZero = true
	} else {
		nsFloat.valueIsZero = false
	}

	if nsFloat.intElement.valueIsPlusOne && nsFloat.fracElement.valueIsZero {

		if nsFloat.numericSign.IsNegative() {
			nsFloat.valueIsMinusOne = true
			nsFloat.valueIsPlusOne = false
		} else {
			nsFloat.valueIsMinusOne = false
			nsFloat.valueIsPlusOne = true
		}

	}

	if nsFloat.intElement.rawNumStrSymbols.hasLeadingMinusSign {

		nsFloat.numStrSymbols.hasLeadingMinusSign = true

		nsFloat.numStrSymbols.hasLeadingPlusSign = false
		nsFloat.numStrSymbols.hasLeadingParenSign = false
		nsFloat.numStrSymbols.hasTrailingParenSign = false

	} else {

		nsFloat.numStrSymbols.hasLeadingMinusSign = false

	}

	if nsFloat.intElement.rawNumStrSymbols.hasLeadingParenSign &&
		nsFloat.fracElement.rawNumStrSymbols.hasTrailingParenSign {

		nsFloat.numStrSymbols.hasLeadingParenSign = true
		nsFloat.numStrSymbols.hasTrailingParenSign = true
		nsFloat.numStrSymbols.hasLeadingTrailingParenSigns = true

		nsFloat.numStrSymbols.hasLeadingPlusSign = false
		nsFloat.numStrSymbols.hasLeadingMinusSign = false

	} else {

		nsFloat.numStrSymbols.hasLeadingParenSign = false
		nsFloat.numStrSymbols.hasTrailingParenSign = false
		nsFloat.numStrSymbols.hasLeadingTrailingParenSigns = false

	}

	isValid, err = new(numStrFloatUtil040).
		isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto(nsFloat)",
			"",
			"Error: After conversion, input parameter 'nsFloat'\n"+
				"failed final validation test and is invalid.",
			err)
	}

	if !isValid {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto(nsFloat)",
			"err == 'nil' isValid == 'false'",
			"Error: After conversion, input parameter 'nsFloat'\n"+
				"failed final validation test and is invalid.",
			errors.New("numStrFloatDto.isValidOnErrorNumStrFloatDto(nsFloat)\n"+
				"isValid == 'false'"))

	}

	return nil
}
