package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFloatUtil080 provides internal deep-copy
// utilities for NumStrFloatDto objects.
type numStrFloatUtil080 struct{}

// cloneInto deep-copies the validated member variable values
// of the source NumStrFloatDto object into the destination
// NumStrFloatDto object.
//
// The source object is re-validated before the copy
// proceeds.  The pointer members 'intElement', 'fracElement',
// 'numType' and 'numericSign' are deep-copied via their
// respective CloneNoError() methods, so the destination
// object never shares memory with the source object.
//
// The method is nil receiver tolerant: calling it on a nil
// pointer receiver returns an error instead of panicking.
//
// # Input Parameters
//
// source *NumStrFloatDto
// Pointer to the NumStrFloatDto object whose member
// variable values are copied into the destination object.
// This parameter must be a non-nil pointer to a valid
// NumStrFloatDto object.
//
// dest *NumStrFloatDto
// Pointer to the destination NumStrFloatDto object
// receiving the source object's member variable values.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, if the source object fails validation,
// or if any copy operation fails.
func (nsfUtil080 *numStrFloatUtil080) cloneInto(
	source *NumStrFloatDto,
	dest *NumStrFloatDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).
		NewErrorGenericConfig(
			"numStrFloatDto_0008000.go",
			"numStrFloatUtil080",
			"cloneInto()")

	if nsfUtil080 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsfUtil080", "", "", "",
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

	isValid, err := new(numStrFloatUtil040).
		isValidOnErrorNumStrFloatDto(source)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto(source)",
			"", "Error: Input parameter 'source' failed testing and is invalid.",
			err)
	}

	if !isValid {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"err == 'nil' isValid == 'false'",
			"Error: Input parameter 'source' failed testing and is invalid.",
			errors.New("numStrFloatDto.isValidOnErrorNumStrFloatDto(source)\n"+
				"isValid == 'false'"))

	}

	if source.intElement == nil {

		return errGenericCfg.GetErrorNativeToFunction(
			"source.intElement",
			"",
			"",
			"",
			"After passing validation test,\n"+
				"source.intElement is nil",
			"Error: After passing validation test,\n"+
				"source.intElement is nil. 'source' is invalid")

	}

	if dest.intElement == nil {

		dest.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	err = source.intElement.CopyOut(dest.intElement)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"CopyOut()",
			"source.intElement.CopyOut(dest.intElement)",
			"",
			err)
	}

	if dest.fracElement == nil {

		dest.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	if source.fracElement == nil {

		return errGenericCfg.GetErrorNativeToFunction(
			"source.fracElement",
			"",
			"",
			"",
			"After passing validation test,\n"+
				"source.fracElement is nil",
			"Error: After passing validation test,\n"+
				"source.fracElement is nil. 'source' is invalid")

	}

	err = source.fracElement.CopyOut(dest.fracElement)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"CopyOut()",
			"source.fracElement.CopyOut(dest.fracElement)",
			"",
			err)
	}

	if source.numType != nil {

		dest.numType = source.numType.CloneNoError()

	} else {
		// source.numType == nil

		return errGenericCfg.GetErrorNativeToFunction(
			"source.numType",
			"",
			"",
			"",
			"After passing validation test,\n"+
				"source.numType is nil",
			"Error: After passing validation test,\n"+
				"source.numType is nil. 'source' is invalid")

	}

	if source.numericSign != nil {

		dest.numericSign = source.numericSign.CloneNoError()

	} else {
		// source.numericSign == nil

		return errGenericCfg.GetErrorNativeToFunction(
			"source.numericSign",
			"",
			"",
			"",
			"After passing validation test,\n"+
				"source.numericSign is nil",
			"Error: After passing validation test,\n"+
				"source.numericSign is nil. 'source' is invalid")

	}

	dest.isValid = source.isValid
	dest.valueIsZero = source.valueIsZero
	dest.valueIsPlusOne = source.valueIsPlusOne
	dest.valueIsMinusOne = source.valueIsMinusOne

	dest.numStrSymbols, err = source.numStrSymbols.CloneOnError()

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"CloneOnError",
			"source.numStrSymbols.CloneOnError()",
			"",
			err)

	}

	isValid, err = new(numStrFloatUtil040).
		isValidOnErrorNumStrFloatDto(dest)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto(dest)",
			"isValid == false",
			"After cloning operation, 'dest' is invalid",
			err)
	}

	return nil
}
