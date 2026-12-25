package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil040 provides internal state-update utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil040 struct{}

// setDecimalSeparatorRunes stores a deep copy of the incoming
// decimalSeparatorRunes rune slice in the host NumStrFracDto
// object's 'decimalSeparatorRunes' member variable.
//
// The method validates that the incoming rune slice is non-empty and
// no longer than five characters.  A nil receiver, a nil input
// object, an empty rune slice, or an over-length rune slice each
// cause an error to be returned.
//
// # Input Parameters
//
// nsFracDto *NumStrFracDto
// Pointer to the host NumStrFracDto object receiving the decimal
// separator rune slice.  This parameter must be a non-nil
// pointer.
//
// decimalSeparatorRunes []rune
// The decimal separator rune characters to store on the host
// object.  This parameter must contain between one and five
// characters, inclusive.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, if the input rune slice is empty, or if the input
// rune slice exceeds the maximum length of five characters.
func (nsFracDtoUtil40 *numStrFracDtoUtil040) setDecimalSeparatorRunes(
	nsFracDto *NumStrFracDto, decimalSeparatorRunes []rune) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0004000.go",
		"numStrFracDtoUtil040",
		"setDecimalSeparatorRunes()")

	if nsFracDtoUtil40 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil40", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFracDto' is a nil pointer")
	}

	lenDecSepRunes := len(decimalSeparatorRunes)

	if lenDecSepRunes == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorRunes", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparatorRunes' is an empty rune slice")
	}

	if lenDecSepRunes > maxDecimalSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorRunes", "", "", "",
			"Invalid method input parameter",
			fmt.Sprintf("Error: Input parameter 'decimalSeparatorRunes' exceeds maximum rune length of %d",
				maxDecimalSeparatorRunes))
	}

	nsFracDto.decimalSeparatorRunes = make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {
		nsFracDto.decimalSeparatorRunes[i] = decimalSeparatorRunes[i]
	}

	_, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	return nil
}
