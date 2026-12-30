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
// 'intElement' [NumStrIntDto] and 'fracElement' [NumStrFracDto]
// member objects from the two components of 'baseStr'.
//
// # Input Parameters
//
// nsFloat *NumStrFloatDto
// Pointer to the host NumStrFloatDto object which be reconfigured
// with new parsed floating point values. An error will be returned
// if this parameter is a nil pointer.
//
// numStrFloat string
// The number string which will be parsed to extract integer and
// fractional numeric digits used to construct a floating point
// numerical value. An error will be returned under the following
// conditions:
//   - If 'numStrFloat' is an empty string.
//   - If 'numStrFloat' does not contain a decimal separator
//     character as specified by input parameter
//     'decimalSeparatorStr'.
//   - If no valid integer numeric digits are contained in
//     'numStrFloat'.
//   - If no valid fractional numeric digits are contained in
//     'numStrFloat'.
//
// decimalSeparatorStr string
// The decimal separator character or characters used to separate
// integer digits from fractional digits in a floating point number
// string. The USA decimal separator is the period or decimal point
// ('.'). In addition to its use in parsing parameter 'numStrFloat',
// the 'decimalSeparatorStr' will be stored internally for later use
// and inspection. An error will be returned under the following
// conditions:
//   - If 'decimalSeparatorStr' is an empty string.
//   - If 'decimalSeparatorStr' contains more than 5-characters.
//
// thousandsSeparatorStr string
// The character or characters used to separate thousands in
// formatted text output or displays. The USA thousands separator is
// the comma (','). While the 'thousandsSeparatorStr' is not used in
// parsing the number string ('numStrFloat') it stored for later use
// in formatting numerical values for display and is also available
// for inspection. An error will be returned under the following
// conditions:
//   - If 'thousandsSeparatorStr' is an empty string.
//   - If 'thousandsSeparatorStr' contains more than 5-characters.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the underlying set operation fails or if any of
// the error conditions cited above are identified.
// or if the post-parse validation of the host fails.
func (nsfU30 *numStrFloatUtil030) setNumStrFloat(
	nsFloat *NumStrFloatDto, numStrFloat string, decimalSeparatorStr string, thousandsSeparatorStr string) error {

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

	if len(numStrFloat) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStrFloat", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStrFloat' is an empty string")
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

	found := strings.Contains(numStrFloat, decimalSeparatorStr)

	if !found {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStrFloat",
			"",
			"",
			"",
			fmt.Sprintf("numStrFloat does NOT contain 'decimalSeparator' \"%s\"", decimalSeparatorStr),
			"Input parameter 'numStrFloat' is invalid")
	}

	strComponents := strings.Split(numStrFloat, decimalSeparatorStr)

	if len(strComponents) != 2 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStrFloat", "", "", "",
			fmt.Sprintf("numStrFloat split on 'decimalSeparator' and\n"+
				"produced %d separate components", len(strComponents)),
			"Error: 'numStrFloat' must contain exactly one valid decimal separator")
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

	err := nsFloat.intElement.SetPureIntDigits(strComponents[0], "", thousandsSeparatorStr)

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
			"Integer element of 'numStrFloat' is invalid",
			"",
			err)
	}

	if !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValidOnError()",
			"isValid == 'false'",
			"Integer element of 'numStrFloat' is invalid classified 'invalid'",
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
