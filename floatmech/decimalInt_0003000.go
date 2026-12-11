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

// setDecIntElementIntFromIntNumStr receives a number string,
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
func (decIntUtil030 *decimalIntUtil030) setDecIntElementIntFromIntNumStr(
	pureIntNumStr string) (*NumStrIntDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"NewFromFloatNumStr()")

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

	numStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := numStrIntDto.SetPureIntDigits(pureIntNumStr)

	if err != nil {

		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetPureIntDigits",
			"numStrIntDto.SetPureIntDigits(pureIntNumStr)",
			"",
			err)
	}

	isValid, err := numStrIntDto.IsValid()

	if err != nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValid()",
			"",
			"",
			err)
	}

	if !isValid {
		return &NumStrIntDto{}, errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("pureIntNumStr = %s", pureIntNumStr),
			"", "", "",
			"After call to NumStrIntDto.SetPureIntDigits(pureIntNumStr)\n"+
				"NumStrIntDto.IsValid() returned 'false'",
			"'pureIntNumStr' generated and invalid NumStrIntDto object")
	}

	return numStrIntDto, nil
}
