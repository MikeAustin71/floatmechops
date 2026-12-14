package floatmech

import (
	"errors"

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
func (nsfUtil20 *numStrFracDtoUtil020) isValidNumStrFracDto(nsFracDto *NumStrFracDto) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0002000.go",
		"numStrFracDtoUtil020",
		"isValidNumStrFracDto()")

	if nsfUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsfUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsfUtil20", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFracDto' is a nil pointer")
	}

	if nsFracDto.isValid == false {

		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsFracDto.isValid == false",
			"", "", "",
			"isValid flag signals invalid NumStrFracDto object",
			"Error: NumStrFracDto object nsFracDto is invalid.\n"+
				"Re-initialize this NumStrFracDto object.")

	}

	if nsFracDto.decimalSeparatorRunes == nil {
		nsFracDto.decimalSeparatorRunes = make([]rune, 1)
		nsFracDto.decimalSeparatorRunes[0] = '.'
	}

	var err1 error

	isFracDtoInvalid := true

	var invalidErrMsg string

	if nsFracDto.fracDigitsAbsValueRunes == nil || len(nsFracDto.fracDigitsAbsValueRunes) == 0 {

		invalidErrMsg = "fracDigitsAbsValueRunes is uninitialized"

		isFracDtoInvalid = true

	} else if nsFracDto.isPopulated == false {

		isFracDtoInvalid = true

		invalidErrMsg = "isPopulated flag set to 'false'"

	} else if nsFracDto.numType == nil || nsFracDto.numType.IsNotValid() {

		isFracDtoInvalid = true

		invalidErrMsg = "numType is invalid"

	} else if nsFracDto.numericSign == nil || !nsFracDto.numericSign.IsValid() {

		isFracDtoInvalid = true

		invalidErrMsg = "numericSign is invalid"

	} else {

		isFracDtoInvalid = false
	}

	if isFracDtoInvalid {

		err1 = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

		return false, errors.Join(errGenericCfg.GetErrorNativeToFunction(
			"nsiDto.intDigitsAbsValueRunes",
			"", "", "",
			invalidErrMsg,
			"Error: NumStrFracDto object is judged 'invalid'.\n"+
				"nsFracDto (NumStrFracDto object) has been set to Empty and Invalid"), err1)

	}

	lenFracDigits := len(nsFracDto.fracDigitsAbsValueRunes)

	var hasNonZeroDigits = false

	for i := range lenFracDigits {

		if nsFracDto.fracDigitsAbsValueRunes[i] > '0' &&
			nsFracDto.fracDigitsAbsValueRunes[i] <= '9' {

			hasNonZeroDigits = true
		}

	}

	if hasNonZeroDigits == false {

		nsFracDto.valueIsZero = true
		nsFracDto.valueIsPlusOne = false
		nsFracDto.valueIsMinusOne = false
		nsFracDto.hasLeadingMinusSign = false
		nsFracDto.hasLeadingParenSign = false
		nsFracDto.hasTrailingParenSign = false
		nsFracDto.numericSign.SetPositive()

	} else {
		// hasNonZeroDigits == true

		nsFracDto.valueIsZero = false

		if lenFracDigits == 1 &&
			nsFracDto.fracDigitsAbsValueRunes[0] == '1' {

			if nsFracDto.numericSign.IsPositive() {
				nsFracDto.valueIsZero = false
				nsFracDto.valueIsPlusOne = true
				nsFracDto.valueIsMinusOne = false
				nsFracDto.hasLeadingMinusSign = false
				nsFracDto.hasLeadingParenSign = false
				nsFracDto.hasTrailingParenSign = false
			} else {
				// Must be negative

				nsFracDto.valueIsZero = false
				nsFracDto.valueIsPlusOne = false
				nsFracDto.valueIsMinusOne = true
				nsFracDto.numericSign.SetNegative()

			}
		}
	}

	nsFracDto.isValid = true
	nsFracDto.isPopulated = true
	nsFracDto.numType.SetFractionPart()
	nsFracDto.numFractionalDigits = uint(lenFracDigits)

	return true, nil
}
