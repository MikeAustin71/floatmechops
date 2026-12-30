package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil030 struct{}

func (decIntUtil030 *decimalIntUtil030) newEmptyDecimalInt() *DecimalInt {

	newDecInt := new(DecimalInt)

	_ = new(decimalIntUtil060).setDecIntEmpty(newDecInt)

	newDecInt.isValid = true

	return newDecInt
}

// getNumStrIntDtoFromNumStr receives a number string,
// parses that string into numeric digits and returns the numeric
// value encapsulated in a NumStrIntDto object.
//
// Input Parameters
// ----------------
//
// pureIntNumStr string
// This is number string containing numeric digits. Eligible
// characters are:
//
//	Numeric digits 0 - 9
//	Leading Minus Sign ('-')
//	Leading Plus Sign ('+')
//	Leading and Trailing Parentheses Example: '(12345)'
//
// Return Parameters
// -----------------
//
// *NumStrIntDto
// A pointer to a NumStrIntDto object. This returned instance
// of NumStrIntDto encapsulates the numeric value passed by
// number string 'pureIntNumStr'.
//
// error
// If the method completes processing without error, this
// returned value is 'nil'. Otherwise, an appropriate error
// message is returned.
func (decIntUtil030 *decimalIntUtil030) getNumStrIntDtoFromNumStr(
	pureIntNumStr string, thousandsSeparatorStr string) (*NumStrIntDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0003000.go",
		"decimalIntUtil030",
		"getNumStrIntDtoFromNumStr()")

	if decIntUtil030 == nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntUtil030 == nil",
			"", "", "",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'decIntUtil030' is nil")
	}

	if len(pureIntNumStr) == 0 {

		return &NumStrIntDto{}, errGenericCfg.GetErrorInputParameterOutOfRange(
			"pureIntNumStr= \"\"",
			"", "", "",
			"Input parameter 'pureIntNumStr' is invalid",
			"Error: Input parameter 'pureIntNumStr' is an empty string")
	}

	if len(thousandsSeparatorStr) == 0 {

		return &NumStrIntDto{}, errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorStr= \"\"",
			"", "", "",
			"Input parameter 'thousandsSeparatorStr' is invalid",
			"Error: Input parameter 'thousandsSeparatorStr' is an empty string")
	}

	numStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := numStrIntDto.SetPureIntDigits(pureIntNumStr, "", thousandsSeparatorStr)

	if err != nil {

		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetPureIntDigits",
			"numStrIntDto.SetPureIntDigits(pureIntNumStr)",
			"",
			err)
	}

	err = numStrIntDto.SetThousandsSeparatorStr(thousandsSeparatorStr)

	if err != nil {

		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetThousandsSeparatorStr",
			"numStrIntDto.SetThousandsSeparatorStr(thousandsSeparatorStr)",
			"",
			err)
	}

	isValid, err := numStrIntDto.IsValidOnError()

	if err != nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValidOnError()",
			"",
			"",
			err)
	}

	if !isValid {
		return &NumStrIntDto{}, errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("pureIntNumStr = %s", pureIntNumStr),
			"", "", "",
			"After call to NumStrIntDto.SetPureIntDigits(pureIntNumStr)\n"+
				"NumStrIntDto.IsValidOnError() returned 'false'",
			"'pureIntNumStr' generated and invalid NumStrIntDto object")
	}

	return numStrIntDto, nil
}

func (decIntUtil030 *decimalIntUtil030) getNumStrFracDtoFromNumStr(
	pureFracNumStr string,
	decimalSeparatorStr string) (*NumStrFracDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0003000.go",
		"decimalIntUtil030",
		"getNumStrFracDtoFromNumStr()")

	if decIntUtil030 == nil {
		return &NumStrFracDto{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntUtil030 == nil",
			"", "", "",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'decIntUtil030' is nil")
	}

	if len(pureFracNumStr) == 0 {

		return &NumStrFracDto{}, errGenericCfg.GetErrorInputParameterOutOfRange(
			"pureFracNumStr= \"\"",
			"", "", "",
			"Input parameter 'pureFracNumStr' is invalid",
			"Error: Input parameter 'pureIntNumStr' is an empty string")
	}

	if len(decimalSeparatorStr) == 0 {

		return &NumStrFracDto{}, errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr= \"\"",
			"", "", "",
			"Input parameter 'decimalSeparatorStr' is invalid",
			"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	numStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := numStrFracDto.SetPureFracDigits(pureFracNumStr, ".")

	if err != nil {

		return &NumStrFracDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"SetPureFracDigits(pureFracNumStr)",
			fmt.Sprintf("pureFracNumStr = %v", pureFracNumStr),
			"",
			err)
	}

	err = numStrFracDto.SetDecimalSeparatorStr(decimalSeparatorStr)

	if err != nil {

		return &NumStrFracDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"SetPureFracDigits(pureFracNumStr)",
			fmt.Sprintf("pureFracNumStr = %v", pureFracNumStr),
			"",
			err)
	}

	err = numStrFracDto.SetDecimalSeparatorStr(decimalSeparatorStr)

	if err != nil {

		return &NumStrFracDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"SetDecimalSeparatorStr(decimalSeparatorStr)",
			fmt.Sprintf("decimalSeparatorStr = %v", decimalSeparatorStr),
			"",
			err)
	}

	return numStrFracDto, nil
}
