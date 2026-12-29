package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil020 provides internal validation utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil020 struct{}

// isValidOnErrorNumStrFracDto performs validation tests on the
// NumStrFracDto object passed as input parameter nsFracDto,
// refreshing that object's member variables and sign/value status
// flags as a side effect.
//
// When the input object's fracDigitsAbsValueRunes slice holds at
// least one non-zero digit, the validator recomputes the object's
// valueIsZero, valueIsPlusOne, valueIsMinusOne and sign flag
// members to match the parsed digits.  When every digit is '0',
// the valueIsZero flag is set and all sign flags are cleared.
//
// If the NumStrFracDto object is invalid, a value of 'false' and
// an error message describing the defect are returned.
//
// If the NumStrFracDto object is valid, values of 'true' and 'nil'
// are returned.
//
// # Input Parameters
//
// nsFracDto *NumStrFracDto
// A pointer to a NumStrFracDto object.  This object will be
// subjected to testing to determine if it is valid or invalid.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// bool
// If input parameter 'nsFracDto' evaluates as a valid
// NumStrFracDto object, a boolean value of 'true' is returned.
// Otherwise, a value of 'false' is returned.
//
// error
// If input parameter 'nsFracDto' evaluates as a valid
// NumStrFracDto object, the error return will be set to nil.  If
// 'nsFracDto' is invalid, this returned error object will contain
// an error message describing the defect.
func (nsFracDtoUtil20 *numStrFracDtoUtil020) isValidOnErrorNumStrFracDto(nsFracDto *NumStrFracDto) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0002000.go",
		"numStrFracDtoUtil020",
		"isValidOnErrorNumStrFracDto()")

	if nsFracDtoUtil20 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil20", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFracDto' is a nil pointer")
	}

	if nsFracDto.isValid == false {

		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsFracDto.isValid",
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

	} else if nsFracDto.numType == nil || !nsFracDto.numType.IsValidNoError() {

		isFracDtoInvalid = true

		invalidErrMsg = "numType is invalid"

	} else if nsFracDto.numericSign == nil || !nsFracDto.numericSign.IsValidNoError() {

		isFracDtoInvalid = true

		invalidErrMsg = "numericSign is invalid"

	} else if nsFracDto.rawNumStrSymbols == nil {

		isFracDtoInvalid = true

		invalidErrMsg = "actualNumStrSymbols is invalid"

	} else if nsFracDto.validNumStrSymbols == nil {

		isFracDtoInvalid = true

		invalidErrMsg = "effectiveNumStrSymbols is invalid"

	} else {

		isFracDtoInvalid = false
	}

	if isFracDtoInvalid {

		err1 = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

		return false, errors.Join(errGenericCfg.GetErrorNativeToFunction(
			"nsFracDto.fracDigitsAbsValueRunes",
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

		// Set all valid Number Symbol Flags to 'false'
		err := nsFracDto.validNumStrSymbols.ClearReset()

		if err != nil {

			return false, errGenericCfg.GetErrorFromFunctionCall(
				"NumStrNumSymbolDto",
				"ClearReset()",
				"nsFracDto.validNumStrSymbols.ClearReset()",
				"",
				err)

		}

		nsFracDto.numericSign.SetPositiveSign()

	} else {
		// hasNonZeroDigits == true

		nsFracDto.valueIsZero = false

		if lenFracDigits == 1 &&
			nsFracDto.fracDigitsAbsValueRunes[0] == '1' {

			if nsFracDto.numericSign.IsPositive() {
				nsFracDto.valueIsZero = false
				nsFracDto.valueIsPlusOne = true
				nsFracDto.valueIsMinusOne = false

				nsFracDto.validNumStrSymbols.hasLeadingMinusSign = false
				nsFracDto.validNumStrSymbols.hasLeadingParenSign = false
				nsFracDto.validNumStrSymbols.hasTrailingParenSign = false
				nsFracDto.validNumStrSymbols.hasLeadingTrailingParenSigns = false

			} else {
				// Must be negative

				nsFracDto.valueIsZero = false
				nsFracDto.valueIsPlusOne = false
				nsFracDto.valueIsMinusOne = true
				nsFracDto.numericSign.SetNegativeSign()

			}
		}
	}

	nsFracDto.isValid = true
	nsFracDto.isPopulated = true
	nsFracDto.numType.SetFractionPart()
	nsFracDto.numFractionalDigits = uint(lenFracDigits)

	return true, nil
}
