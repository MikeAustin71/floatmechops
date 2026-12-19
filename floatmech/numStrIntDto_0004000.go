package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrIntDtoUtil040 provides internal state-update utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil040 struct{}

// setThousandsSeparatorRunes stores a deep copy of the incoming
// thousandsSeparatorRunes rune slice in the host NumStrIntDto
// object's 'thousandsSeparatorRunes' member variable.
//
// The method validates that the incoming rune slice is non-empty and
// no longer than five characters.  A nil receiver, a nil input
// object, an empty rune slice, or an over-length rune slice each
// cause an error to be returned.
//
// Input Parameters
// ----------------
//
// nsIntDto *NumStrIntDto
// Pointer to the host NumStrIntDto object receiving the
// thousands separator rune slice.  This parameter must be a
// non-nil pointer.
//
// thousandsSeparatorRunes []rune
// The thousands separator rune characters to store on the host
// object.  This parameter must contain between one and five
// characters, inclusive.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, if the input rune slice is empty, or if the input
// rune slice exceeds the maximum length of five characters.
func (nsiUtil40 *numStrIntDtoUtil040) setThousandsSeparatorRunes(
	nsIntDto *NumStrIntDto, thousandsSeparatorRunes []rune) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0004000.go",
		"numStrIntDtoUtil040",
		"setThousandsSeparatorRunes()")

	if nsiUtil40 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil40", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' is a nil pointer")
	}

	lenThousandsSepRunes := len(thousandsSeparatorRunes)

	if lenThousandsSepRunes == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorRunes", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'thousandsSeparatorRunes' is an empty rune slice")
	}

	if lenThousandsSepRunes > maxThousandsSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorRunes", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'thousandsSeparatorRunes' exceeds maximum rune length of 5")
	}

	nsIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSepRunes)

	for i := range lenThousandsSepRunes {
		nsIntDto.thousandsSeparatorRunes[i] = thousandsSeparatorRunes[i]
	}

	return nil
}

// newZeroNumStrIntDto creates and returns a pointer to a newly
// allocated NumStrIntDto object whose member variables are
// initialized to a valid state with a numeric value of zero.
//
// The returned object encapsulates a single '0' integer digit, a
// positive numeric sign, and a default comma thousands separator.
// The returned object is owned exclusively by the caller.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumStrIntDto
// Pointer to a newly allocated NumStrIntDto object in a valid
// state with a numeric value of zero.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if zero-state initialization of
// the new object fails.
func (nsiUtil40 *numStrIntDtoUtil040) newZeroNumStrIntDto() (*NumStrIntDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0004000.go",
		"numStrIntDtoUtil040",
		"setThousandsSeparatorRunes()")

	newNumStrIntDto := new(NumStrIntDto)

	var err1, err2 error

	if nsiUtil40 == nil {

		err1 = errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil40", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")

	}

	err2 = new(numStrIntDtoUtil050).setNumStrIntDtoZeroAndValid(newNumStrIntDto)

	if err1 != nil || err2 != nil {

		return newNumStrIntDto, errors.Join(err1, err2)
	}

	return newNumStrIntDto, nil
}
