package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrIntDtoUtil020 provides internal validation utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil020 struct{}

// isValidOnErrorNumStrIntDto validates the incoming NumStrIntDto
// object passed as input parameter nsiDto.
//
// On success, the input object's member variables are refreshed
// (its 'numIntegerDigits', sign and value flags are recomputed)
// and its 'isValid' flag is set to 'true'.  If validation fails,
// the input object is reset to an invalid state via the
// numStrIntDtoUtil060.setEmptyAndInvalid() utility method and an
// error is returned.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nsiDto *NumStrIntDto
// Pointer to the NumStrIntDto object subject to validation.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// bool
// Returns 'true' if the input object passes validation; otherwise
// 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, or if the input object fails validation.
func (nsiDtoUtil20 *numStrIntDtoUtil020) isValidOnErrorNumStrIntDto(nsiDto *NumStrIntDto) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0002000.go",
		"numStrIntDtoUtil020",
		"isValidOnErrorNumStrIntDto()")

	if nsiDtoUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil20' is 'nil'")
	}

	if nsiDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsiDto' is a nil pointer")
	}

	if nsiDto.isValid == false {

		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsiDto.isValid == false",
			"", "", "",
			"isValid flag signals invalid NumStrIntDto object",
			"Error: NumStrIntDto object nsiDto is invalid.\n"+
				"Re-initialize this NumStrIntDto object.")

	}

	if nsiDto.thousandsSeparatorRunes == nil {
		nsiDto.thousandsSeparatorRunes = make([]rune, 1)
		nsiDto.thousandsSeparatorRunes[0] = ','
	}

	var isIntDtoInvalid bool
	var invalidErrMsg string

	if nsiDto.intDigitsAbsValueRunes == nil || len(nsiDto.intDigitsAbsValueRunes) == 0 {

		invalidErrMsg = "intDigitsAbsValueRunes is uninitialized"

		isIntDtoInvalid = true

	} else if nsiDto.isPopulated == false {

		invalidErrMsg = "nsiDto.isPopulated flag is set to 'false'"

		isIntDtoInvalid = true

	} else if nsiDto.numType == nil || !nsiDto.numType.IsValidNoError() {

		invalidErrMsg = "nsiDto.numType is invalid"

		isIntDtoInvalid = true

	} else if nsiDto.numericSign == nil || !nsiDto.numericSign.IsValidNoError() {

		invalidErrMsg = "nsiDto.numericSign is invalid"

		isIntDtoInvalid = true

	} else {

		isIntDtoInvalid = false
	}

	if isIntDtoInvalid {

		var err1 error

		err1 = new(numStrIntDtoUtil060).setEmptyAndInvalid(nsiDto)

		return false, errors.Join(errGenericCfg.GetErrorNativeToFunction(
			"nsiDto.intDigitsAbsValueRunes",
			"", "", "",
			invalidErrMsg,
			"Error: NumStrIntDto object is judged 'invalid'.\n"+
				"nsiDto (NumStrIntDto object) has been set to Empty and Invalid"), err1)
	}

	lenIntDigits := len(nsiDto.intDigitsAbsValueRunes)

	nsiDto.numIntegerDigits = uint(lenIntDigits)

	nsiDto.isValid = false
	nsiDto.isPopulated = true
	nsiDto.valueIsZero = false
	nsiDto.valueIsPlusOne = false
	nsiDto.valueIsMinusOne = false

	nsiDto.numType.SetInteger()

	if nsiDto.hasLeadingParenSign && nsiDto.hasTrailingParenSign {
		nsiDto.hasLeadingTrailingParenSigns = true
	}

	if nsiDto.hasLeadingMinusSign || nsiDto.hasLeadingTrailingParenSigns {

		if nsiDto.valueIsZero {
			nsiDto.numericSign.SetPositiveSign()
		} else {
			nsiDto.numericSign.SetNegativeSign()
		}

	}

	if lenIntDigits == 1 && nsiDto.intDigitsAbsValueRunes[0] == '0' {
		nsiDto.valueIsZero = true
		nsiDto.numericSign.SetPositiveSign()
	}

	if lenIntDigits == 1 && nsiDto.intDigitsAbsValueRunes[0] == '1' {

		if nsiDto.numericSign.IsNegative() {
			nsiDto.valueIsMinusOne = true
			nsiDto.valueIsPlusOne = false

		} else {
			nsiDto.valueIsPlusOne = true
			nsiDto.valueIsMinusOne = false
		}
	}

	nsiDto.isValid = true
	nsiDto.numIntegerDigits = uint(len(nsiDto.intDigitsAbsValueRunes))

	return true, nil
}
