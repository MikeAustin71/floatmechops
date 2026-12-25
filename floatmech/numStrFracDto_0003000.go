package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil030 provides internal state-reset utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil030 struct{}

// setInvalid resets the incoming NumStrFracDto object to an invalid
// state by clearing all of its member variable values.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.  A nil input
// object passed as parameter nsFracDto is also rejected with an
// error.
//
// # Invalid State - Definition
// BE ADVISED, Creating an instance of NumStrFracDto (nsFracDto) in
// an invalid state means that:
// - numStrFracDto.isValid = false
// - numStrFracDto.isPopulated = false
// - numStrFracDto.numType (NumericValueType) = Invalid
// - numStrFracDto.numericSign (NumericSignType) = Invalid
// - numStrFracDto.fracDigitsAbsValueRunes = make([]rune, 0)
// - numStrFracDto.decimalSeparatorRunes = make([]rune, 0)
// - numStrFracDto.valueIsZero = false
//
// # Input Parameters
//
// nsFracDto *NumStrFracDto
// Pointer to the NumStrFracDto object to be placed into an
// invalid state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nsFracDtoUtil30 *numStrFracDtoUtil030) setInvalid(nsFracDto *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0003000.go",
		"numStrFracDtoUtil030",
		"setInvalid()")

	if nsFracDtoUtil30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil30", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto",
			"",
			"",
			"",
			"nsFracDto == 'nil'",
			"Error: Input parameter 'nsFracDto' is a 'nil' pointer")
	}

	new(numStrFracDtoUtil090).setInvalidNumStrFracDto(nsFracDto)

	return nil
}
