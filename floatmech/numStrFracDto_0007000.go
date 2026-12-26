package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numStrFracDtoUtil070 provides internal mutex locking and
// unlocking utilities for pairs of NumStrFracDto objects.
type numStrFracDtoUtil070 struct{}

// lockPairNumStrFracDtoTypes acquires the mutexes of two
// NumStrFracDto objects in globally consistent lock order
// so deadlock conditions are eliminated.
//
// # Input Parameters
//
// a *NumStrFracDto
// Pointer to the first NumStrFracDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrFracDto
// Pointer to the second NumStrFracDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the lock operation fails.
func (nsFracDtoUtil70 *numStrFracDtoUtil070) lockPairNumStrFracDtoTypes(
	a *NumStrFracDto, b *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0007000.go",
		"numStrFracDtoUtil070",
		"lockPairNumStrFracDtoTypes()")

	if nsFracDtoUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFracDtoUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrFracDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrFracDto) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"lockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"",
			"",
			err)

	}

	return nil
}

// unlockPairNumStrFracDtoTypes releases the mutexes acquired
// by lockPairNumStrFracDtoTypes() in the exact reverse
// order of acquisition.
//
// This helper must only be called after a successful call to
// lockPairNumStrFracDtoTypes() with the same two object
// pointers.
//
// # Input Parameters
//
// a *NumStrFracDto
// Pointer to the first NumStrFracDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrFracDto
// Pointer to the second NumStrFracDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the unlock operation fails.
func (nsFracDtoUtil70 *numStrFracDtoUtil070) unlockPairNumStrFracDtoTypes(
	a *NumStrFracDto, b *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0007000.go",
		"numStrFracDtoUtil070",
		"unlockPairNumStrFracDtoTypes()")

	if nsFracDtoUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFracDtoUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrFracDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrFracDto) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"",
			"",
			err)

	}

	return nil
}
