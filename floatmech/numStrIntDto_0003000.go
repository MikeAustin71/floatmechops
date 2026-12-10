package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrIntDtoUtil030 provides internal state-reset utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil030 struct{}

// setInvalid resets the incoming NumStrIntDto object to an invalid
// state by clearing all of its member variable values.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.  A nil input
// object passed as parameter nsIntDto is also rejected with an
// error.
//
// Input Parameters
// ----------------
//
// nsIntDto *NumStrIntDto
// Pointer to the NumStrIntDto object to be placed into an
// invalid state.  This parameter must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nsiUtil30 *numStrIntDtoUtil030) setInvalid(nsIntDto *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0003000.go",
		"numStrIntDtoUtil030",
		"setInvalid()")

	if nsiUtil30 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil30", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' is a nil pointer")
	}

	err := new(numStrIntDtoUtil060).setEmptyAndValid(nsIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil060",
			"setEmptyAndValid()",
			"",
			"",
			err)
	}

	nsIntDto.isValid = false

	nsIntDto.isEmptyAndValid = false

	return nil
}
