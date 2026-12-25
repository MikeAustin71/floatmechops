package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numStrIntDtoUtil070 provides internal mutex locking and
// unlocking utilities for pairs of NumStrIntDto objects.
type numStrIntDtoUtil070 struct{}

// lockPairNumStrIntDtoTypes acquires the mutexes of two
// NumStrIntDto objects in globally consistent lock order
// so deadlock conditions are eliminated.
//
// # Input Parameters
//
// a *NumStrIntDto
// Pointer to the first NumStrIntDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrIntDto
// Pointer to the second NumStrIntDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the lock operation fails.
func (nsiDtoUtil070 *numStrIntDtoUtil070) lockPairNumStrIntDtoTypes(
	a *NumStrIntDto, b *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0007000.go",
		"numStrIntDtoUtil070",
		"lockPairNumStrIntDtoTypes()")

	if nsiDtoUtil070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil070", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil070' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrIntDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrIntDto) is a nil pointer")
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

// unlockPairNumStrIntDtoTypes releases the mutexes acquired
// by lockPairNumStrIntDtoTypes() in the exact reverse
// order of acquisition.
//
// This helper must only be called after a successful call to
// lockPairNumStrIntDtoTypes() with the same two object
// pointers.
//
// # Input Parameters
//
// a *NumStrIntDto
// Pointer to the first NumStrIntDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrIntDto
// Pointer to the second NumStrIntDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the unlock operation fails.
func (nsiDtoUtil070 *numStrIntDtoUtil070) unlockPairNumStrIntDtoTypes(
	a *NumStrIntDto, b *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0007000.go",
		"numStrIntDtoUtil070",
		"unlockPairNumStrIntDtoTypes()")

	if nsiDtoUtil070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil070", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil070' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrIntDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrIntDto) is a nil pointer")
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
