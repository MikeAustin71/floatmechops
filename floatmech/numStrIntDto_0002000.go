package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrIntDtoUtil020 provides internal validation utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil020 struct{}

// isValidNumStrIntDto re-validates the host numStrIntDtoUtil020
// pointer receiver and the incoming NumStrIntDto object passed as
// input parameter nsiDto.
//
// On success, the input object's member variables are refreshed and
// the 'isValid' flag is set to 'true'.  If validation fails, the
// input object is reset to an invalid state via the
// numStrIntDtoUtil030.setInvalid() utility method and an error is
// returned.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// Input Parameters
// ----------------
//
// nsiDto *NumStrIntDto
// Pointer to the NumStrIntDto object subject to validation.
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
func (nsiUtil20 *numStrIntDtoUtil020) isValidNumStrIntDto(nsiDto *NumStrIntDto) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0002000.go",
		"numStrIntDtoUtil020",
		"isValidNumStrIntDto()")

	if nsiUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsiDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsiDto' is a nil pointer")
	}

	if nsiDto.thousandsSeparatorRunes == nil {
		nsiDto.thousandsSeparatorRunes = make([]rune, 1)
		nsiDto.thousandsSeparatorRunes[0] = ','
	}

	if nsiDto.intDigitsAbsValueRunes == nil {
		// nsiDto.intDigitsAbsValueRunes was never
		// initialized
		if nsiDto.intDigitsAbsValueRunes == nil {
			nsiDto.intDigitsAbsValueRunes = make([]rune, 0)
		}

		_ = new(numStrIntDtoUtil030).setInvalid(nsiDto)

		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsiDto.intDigitsAbsValueRunes",
			"", "", "",
			"nsiDto.intDigitsAbsValueRunes = nil",
			"Error: NumStrIntDto object is uninitialized.\n"+
				"nsiDto.intDigitsAbsValueRunes rune array is nil")
	}

	lenIntDigits := len(nsiDto.intDigitsAbsValueRunes)

	if lenIntDigits == 0 {

		err := new(numStrIntDtoUtil060).setEmptyAndValid(nsiDto)

		if err != nil {
			return false, errGenericCfg.GetErrorFromFunctionCall(
				"numStrIntDtoUtil060",
				"setEmptyAndValid",
				"",
				"",
				err)
		}

		return true, err
	}

	nsiDto.isValid = false
	nsiDto.isPopulated = true
	nsiDto.valueIsZero = false
	nsiDto.valueIsPlusOne = false
	nsiDto.valueIsMinusOne = false

	if nsiDto.numType == nil {
		nsiDto.numType = new(NumericValueType).NewNumericValueType()
	}

	nsiDto.numType.SetInteger()

	if nsiDto.numericSign == nil {
		nsiDto.numericSign = new(NumericSignType).NewNumericSignType()
	}

	nsiDto.numericSign.SetInvalid()

	if lenIntDigits == 1 && nsiDto.intDigitsAbsValueRunes[0] == '0' {
		nsiDto.valueIsZero = true
		nsiDto.numericSign.SetPositive()
	}

	nsiDto.numIntegerDigits = uint(lenIntDigits)

	if nsiDto.hasLeadingMinusSign || (nsiDto.hasLeadingParenSign && nsiDto.hasTrailingParenSign) {

		if nsiDto.valueIsZero {
			nsiDto.numericSign.SetPositive()
		} else {
			nsiDto.numericSign.SetNegative()
		}

	}

	if lenIntDigits == 1 && nsiDto.intDigitsAbsValueRunes[0] == '1' {

		if nsiDto.numericSign.IsNegative() {
			nsiDto.valueIsMinusOne = true
		} else {
			nsiDto.valueIsPlusOne = true
		}
	}

	if !nsiDto.numericSign.IsNegative() {
		nsiDto.numericSign.SetPositive()
	}

	nsiDto.isValid = true

	nsiDto.numType.SetInteger()

	return true, nil
}
