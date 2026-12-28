package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil060 provides internal deep-copy utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil060 struct{}

// cloneInto deep-copies the validated member variable values of
// the source NumStrFracDto object into the destination
// NumStrFracDto object.
//
// The source object is re-validated before the copy proceeds.
// The slice members 'fracDigitsAbsValueRunes' and
// 'decimalSeparatorRunes' are copied element-by-element and the
// pointer members 'numType' and 'numericSign' are copied via
// their respective Clone() methods, so the destination object
// never shares memory with the source object.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// source *NumStrFracDto
// Pointer to the NumStrFracDto object whose member variable
// values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid NumStrFracDto
// object.
//
// dest *NumStrFracDto
// Pointer to the destination NumStrFracDto object receiving
// the source object's member variable values.  This parameter
// must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, if the source object fails validation, or if any
// copy operation fails.
func (nsFracDtoUtil60 *numStrFracDtoUtil060) cloneInto(source *NumStrFracDto, dest *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0006000.go",
		"numStrFracDtoUtil060",
		"cloneInto()")

	if nsFracDtoUtil60 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil60", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if source == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'source' is a nil pointer")
	}

	if dest == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"dest", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'dest' is a nil pointer")
	}

	var err error
	var isValid bool

	// validate 'source'
	isValid, err = new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(source)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto(source) == 'false'",
			"Error: 'source' is not a valid NumStrFracDto",
			err)

	}

	dest.isValid = source.isValid
	dest.isPopulated = source.isPopulated
	dest.valueIsZero = source.valueIsZero
	dest.valueIsPlusOne = source.valueIsPlusOne

	dest.actualNumStrSymbols = source.actualNumStrSymbols.CloneNoError()

	dest.effectiveNumStrSymbols = source.effectiveNumStrSymbols.CloneNoError()

	dest.valueIsMinusOne = source.valueIsMinusOne

	dest.numType = source.numType.CloneNoError()
	dest.numericSign = source.numericSign.CloneNoError()
	dest.hasLeadingMinusSign = source.hasLeadingMinusSign
	dest.hasLeadingParenSign = source.hasLeadingParenSign
	dest.hasTrailingParenSign = source.hasTrailingParenSign
	dest.hasLeadingPlusSign = source.hasLeadingPlusSign

	lenSrcFracDigitRunes := len(source.fracDigitsAbsValueRunes)

	dest.fracDigitsAbsValueRunes = make([]rune, lenSrcFracDigitRunes)

	for i := range lenSrcFracDigitRunes {

		dest.fracDigitsAbsValueRunes[i] = source.fracDigitsAbsValueRunes[i]
	}

	dest.numFractionalDigits = source.numFractionalDigits

	lenSrcDecSepRunes := len(source.decimalSeparatorRunes)

	dest.decimalSeparatorRunes = make([]rune, lenSrcDecSepRunes)

	for i := range lenSrcDecSepRunes {
		dest.decimalSeparatorRunes[i] = source.decimalSeparatorRunes[i]
	}

	// validate dest after configuration
	isValid, err = new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(dest)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto(dest)",
			"'dest' is not a valid NumStrFracDto",
			err)
	}

	if !isValid {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto(dest) == 'false'",
			"Error: 'dest' is not a valid NumStrFracDto",
			err)

	}

	return nil
}
