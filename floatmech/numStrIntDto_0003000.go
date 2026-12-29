package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrIntDtoUtil030 provides internal state-reset utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil030 struct{}

// cloneInto deep-copies the validated member variable values of
// the source NumStrIntDto object into the destination NumStrIntDto
// object.
//
// The source object is re-validated before the copy proceeds.  The
// slice members 'intDigitsAbsValueRunes' and
// 'thousandsSeparatorRunes' are copied element-by-element and the
// pointer members 'numType' and 'numericSign' are copied via their
// respective CopyIn() methods, so the destination object never shares
// memory with the source object.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// source *NumStrIntDto
// Pointer to the NumStrIntDto object whose member variable
// values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid
// NumStrIntDto object.
//
// dest *NumStrIntDto
// Pointer to the destination NumStrIntDto object receiving
// the source object's member variable values.  This
// parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, if the source object fails validation, or if any
// copy operation fails.
func (nsiDtoUtil030 *numStrIntDtoUtil030) cloneInto(source *NumStrIntDto, dest *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0003000.go",
		"numStrIntDtoUtil030",
		"cloneInto()")

	if nsiDtoUtil030 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil030", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil030' is a 'nil' pointer")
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

	isValid, err1 := new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(source)

	if err1 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(source)",
			"Input parameter 'source' failed validation",
			"",
			err1)
	}

	if !isValid {
		return errGenericCfg.GetErrorNativeToFunction(
			"source", "", "", "",
			"Input parameter 'source' failed validation",
			"Error: Input parameter 'source' failed testing and is invalid.\n"+
				"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'")
	}

	dest.isValid = source.isValid
	dest.isPopulated = source.isPopulated
	dest.valueIsZero = source.valueIsZero
	dest.valueIsPlusOne = source.valueIsPlusOne
	dest.valueIsMinusOne = source.valueIsMinusOne

	err1 = dest.numType.CopyIn(source.numType)

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumericValueType",
			"CopyIn(source.numType)",
			"", "",
			err1)
	}

	err1 = dest.numericSign.CopyIn(source.numericSign)

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumericSignType",
			"CopyIn(source.numericSign)",
			"", "",
			err1)
	}

	dest.rawNumStrSymbols, err1 = source.rawNumStrSymbols.CloneOnError()

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"CloneOnError()",
			"source.rawNumStrSymbols.CloneOnError()",
			"",
			err1)
	}

	dest.validNumStrSymbols, err1 = source.validNumStrSymbols.CloneOnError()

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"CloneOnError()",
			"source.validNumStrSymbols.CloneOnError()",
			"",
			err1)
	}

	dest.numIntegerDigits = source.numIntegerDigits

	lenSourceRuneArray := len(source.intDigitsAbsValueRunes)

	dest.intDigitsAbsValueRunes = make([]rune, lenSourceRuneArray)

	for i := range lenSourceRuneArray {
		dest.intDigitsAbsValueRunes[i] = source.intDigitsAbsValueRunes[i]
	}

	lenSourceRuneArray = len(source.thousandsSeparatorRunes)

	dest.thousandsSeparatorRunes = make([]rune, lenSourceRuneArray)

	for i := range lenSourceRuneArray {
		dest.thousandsSeparatorRunes[i] = source.thousandsSeparatorRunes[i]
	}

	isValid, err1 = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(dest)

	if err1 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(dest)",
			"After cloning, 'dest' failed validation",
			"",
			err1)
	}

	if !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(dest)",
			"'dest' shows isValid == 'false'",
			"After cloning, 'dest' failed validation",
			errors.New("isValid == 'false')"))
	}

	return nil
}
