package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFloatUtil040 provides internal validation utilities for
// NumStrFloatDto objects.
type numStrFloatUtil040 struct{}

// isValidOnErrorNumStrFloatDto performs validation tests on a single
// NumStrFloatDto object passed as input parameter nsFloat.
//
// The validation operation checks the status of the type's two main
// components, 'intElement' (*NumStrIntDto) and 'fracElement'
// (*NumStrFracDto), by delegating to each component's own
// IsValidOnError() public method.
//
// A nil 'intElement' or 'fracElement' member is initialized to a new
// default instance before validation proceeds.
//
// If the NumStrFloatDto object is invalid, a value of 'false' and an
// error message describing the defect are returned.
//
// If the NumStrFloatDto object is valid, values of 'true' and 'nil'
// are returned.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nsFloat *NumStrFloatDto
// A pointer to a NumStrFloatDto object.  This object will be
// subjected to testing to determine if it is valid or invalid.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// bool
// If input parameter 'nsFloat' evaluates as a valid
// NumStrFloatDto object, a boolean value of 'true' is returned.
// Otherwise, a value of 'false' is returned.
//
// error
// If input parameter 'nsFloat' evaluates as a valid
// NumStrFloatDto object, the error return will be set to nil.  If
// 'nsFloat' is invalid, this returned error object will contain
// an error message describing the defect.
func (nsfU40 *numStrFloatUtil040) isValidOnErrorNumStrFloatDto(nsFloat *NumStrFloatDto) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0004000.go",
		"numStrFloatUtil040",
		"isValidOnErrorNumStrFloatDto()")

	if nsfU40 == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"numStrFloatUtil040", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFloat' is a nil pointer")
	}

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	if nsFloat.numStrSymbols == nil {

		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsFloat.numStrSymbols",
			"",
			"",
			"",
			"nsFloat.numStrSymbols == nil",
			"nsFloat.numStrSymbols is 'nil' and invalid")
	}

	isValidIntElement, errIntElement := nsFloat.intElement.IsValidOnError()

	isValidFracElement, errFracElement := nsFloat.fracElement.IsValidOnError()

	if !isValidIntElement || !isValidFracElement {

		nsFloat.isValid = false

		nsFloat.valueIsZero = false
		nsFloat.valueIsPlusOne = false
		nsFloat.valueIsMinusOne = false

		nsFloat.numStrSymbols = new(NumStrNumSymbolDto)

		if !isValidIntElement && !isValidFracElement {
			return false, errors.Join(errGenericCfg.GetErrorFromFunctionCall(
				"NumStrIntDto",
				"IsValidOnError()",
				"", "",
				errIntElement), errGenericCfg.GetErrorFromFunctionCall(
				"NumStrFracDto",
				"IsValidOnError()",
				"", "",
				errFracElement))
		}

		if !isValidIntElement {
			return false, errIntElement
		}

		return false, errFracElement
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

	if nsFloat.intElement.valueIsPlusOne &&
		nsFloat.fracElement.valueIsZero {

		if nsFloat.numericSign.IsNegative() {

			nsFloat.valueIsMinusOne = true

			nsFloat.valueIsPlusOne = false

		} else {

			nsFloat.valueIsMinusOne = false

			nsFloat.valueIsPlusOne = true
		}
	}

	if nsFloat.intElement.validNumStrSymbols.hasLeadingMinusSign {

		nsFloat.numStrSymbols.hasLeadingMinusSign = true
		nsFloat.numStrSymbols.hasLeadingParenSign = false
		nsFloat.numStrSymbols.hasTrailingParenSign = false
		nsFloat.numStrSymbols.hasLeadingTrailingParenSigns = false
		nsFloat.numStrSymbols.hasLeadingPlusSign = false

	} else {

		nsFloat.numStrSymbols.hasLeadingMinusSign = false

	}

	if nsFloat.intElement.validNumStrSymbols.hasLeadingParenSign &&
		nsFloat.fracElement.rawNumStrSymbols.hasTrailingParenSign {

		nsFloat.numStrSymbols.hasLeadingParenSign = true
		nsFloat.numStrSymbols.hasTrailingParenSign = true
		nsFloat.numStrSymbols.hasLeadingTrailingParenSigns = true

		nsFloat.numStrSymbols.hasLeadingMinusSign = false
		nsFloat.numStrSymbols.hasLeadingPlusSign = false

	} else {

		nsFloat.numStrSymbols.hasLeadingParenSign = false
		nsFloat.numStrSymbols.hasTrailingParenSign = false
		nsFloat.numStrSymbols.hasLeadingTrailingParenSigns = false

	}

	return nsFloat.isValid, nil
}
