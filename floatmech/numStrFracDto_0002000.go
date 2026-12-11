package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil020 provides internal validation utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil020 struct{}

// isValidNumStrFracDto re-validates the host numStrFracDtoUtil020
// pointer receiver and the incoming NumStrFracDto object passed as
// input parameter nsFracDto.
//
// On success, the input object's member variables are refreshed and
// the 'isValid' flag is set to 'true'.  If validation fails, the
// input object is reset to an invalid state via the
// numStrFracDtoUtil030.setInvalid() utility method and an error is
// returned.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// Input Parameters
// ----------------
//
// nsFracDto *NumStrFracDto
// Pointer to the NumStrFracDto object subject to validation.
// This parameter must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the input object passes validation; otherwise
// 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, or if the input object fails validation.
func (nsiUtil20 *numStrFracDtoUtil020) isValidNumStrFracDto(nsFracDto *NumStrFracDto) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0002000.go",
		"numStrFracDtoUtil020",
		"isValidNumStrFracDto()")

	if nsiUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFracDto' is a nil pointer")
	}

	nsFracDto.isValid = false
	nsFracDto.isPopulated = false
	nsFracDto.valueIsZero = false
	nsFracDto.valueIsPlusOne = false
	nsFracDto.valueIsMinusOne = false

	if nsFracDto.numType == nil {
		nsFracDto.numType = new(NumericValueType).NewNumericValueType()
	}

	if nsFracDto.decimalSeparatorRunes == nil ||
		len(nsFracDto.decimalSeparatorRunes) == 0 {

		nsFracDto.decimalSeparatorRunes = make([]rune, 1)

		nsFracDto.decimalSeparatorRunes[0] = '.'
	}

	nsFracDto.numType.SetFractionPart()

	if nsFracDto.numericSign == nil {

		nsFracDto.numericSign = new(NumericSignType).NewNumericSignType()
	}

	nsFracDto.numericSign.SetInvalid()

	nsFracDto.numFractionalDigits = uint(len(nsFracDto.fracDigitsAbsValueRunes))

	if nsFracDto.numFractionalDigits == 0 {
		err := errGenericCfg.GetErrorNativeToFunction(
			"nsFracDto", "", "", "",
			"Invalid NumStrFracDto object state",
			"Error: Input parameter 'nsFracDto' has an empty numeric digits array")

		_ = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

		return false, err
	}

	// Number fractional digits is greater than zero
	nsFracDto.isPopulated = true

	nsFracDto.valueIsZero = true

	for _, char := range nsFracDto.fracDigitsAbsValueRunes {

		if char >= '1' && char <= '9' {
			nsFracDto.valueIsZero = false
		}

	}

	if nsFracDto.hasLeadingMinusSign || (nsFracDto.hasLeadingParenSign && nsFracDto.hasTrailingParenSign) {

		if nsFracDto.valueIsZero {
			nsFracDto.numericSign.SetPositive()
		} else {
			nsFracDto.numericSign.SetNegative()
		}

	}

	if nsFracDto.numFractionalDigits == 1 && nsFracDto.fracDigitsAbsValueRunes[0] == '1' {

		if nsFracDto.numericSign.IsNegative() {
			nsFracDto.valueIsMinusOne = true
		} else {
			nsFracDto.valueIsPlusOne = true
		}
	}

	if !nsFracDto.numericSign.IsNegative() {
		nsFracDto.numericSign.SetPositive()
	}

	nsFracDto.isValid = true

	nsFracDto.numType.SetFractionPart()

	return true, nil
}
