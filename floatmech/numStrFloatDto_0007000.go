package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numStrFloatUtil070 provides internal mutex locking and
// unlocking utilities for pairs of NumStrFloatDto objects.
type numStrFloatUtil070 struct{}

// lockPairNumStrFloatDtoTypes acquires the mutexes of two
// NumStrFloatDto objects in globally consistent lock order
// so deadlock conditions are eliminated.
//
// # Input Parameters
//
// a *NumStrFloatDto
// Pointer to the first NumStrFloatDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrFloatDto
// Pointer to the second NumStrFloatDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the lock operation fails.
func (nsfUtil070 *numStrFloatUtil070) lockPairNumStrFloatDtoTypes(
	a *NumStrFloatDto, b *NumStrFloatDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).
		NewErrorGenericConfig(
			"numStrFloatDto_0007000.go",
			"numStrFloatUtil070",
			"lockPairNumStrFloatDtoTypes()")

	if nsfUtil070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsfUtil070", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).
		lockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"lockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"", "",
			err)
	}

	return nil
}

// unlockPairNumStrFloatDtoTypes releases the mutexes acquired
// by lockPairNumStrFloatDtoTypes() in the exact reverse
// order of acquisition.
//
// This helper must only be called after a successful call to
// lockPairNumStrFloatDtoTypes() with the same two object
// pointers.
//
// # Input Parameters
//
// a *NumStrFloatDto
// Pointer to the first NumStrFloatDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrFloatDto
// Pointer to the second NumStrFloatDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the unlock operation fails.
func (nsfUtil070 *numStrFloatUtil070) unlockPairNumStrFloatDtoTypes(
	a *NumStrFloatDto, b *NumStrFloatDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).
		NewErrorGenericConfig(
			"numStrFloatDto_0007000.go",
			"numStrFloatUtil070",
			"unlockPairNumStrFloatDtoTypes()")

	if nsfUtil070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsfUtil070", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).
		unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"", "",
			err)
	}

	return nil
}
