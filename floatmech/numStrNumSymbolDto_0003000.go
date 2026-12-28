package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numStrNumSymbolDtoUtil030 provides internal mutex locking and
// unlocking utilities for pairs of [NumStrNumSymbolDto] objects.
type numStrNumSymbolDtoUtil030 struct{}

// lockPairNumStrNumSymbolDtoTypes acquires the mutexes of two
// NumStrNumSymbolDto objects in globally consistent lock order
// so deadlock conditions are eliminated.
//
// # Input Parameters
//
// a *NumStrNumSymbolDto
// Pointer to the first NumStrNumSymbolDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrNumSymbolDto
// Pointer to the second NumStrNumSymbolDto object whose
// mutex will be locked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the lock operation fails.
func (nsSymDtoU030 *numStrNumSymbolDtoUtil030) lockPairNumStrNumSymbolDtoTypes(
	a *NumStrNumSymbolDto, b *NumStrNumSymbolDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0003000.go",
		"numStrNumSymbolDtoUtil030",
		"lockPairNumStrNumSymbolDtoTypes()")

	if nsSymDtoU030 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDtoU030", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDtoU030' is 'nil'")
	}

	if a == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrNumSymbolDto) is a nil pointer")
	}

	if b == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrNumSymbolDto) is a nil pointer")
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

// unlockPairNumStrNumSymbolDtoTypes releases the mutexes acquired
// by lockPairNumStrNumSymbolDtoTypes() in the exact reverse
// order of acquisition.
//
// This helper must only be called after a successful call to
// lockPairNumStrNumSymbolDtoTypes() with the same two object
// pointers.
//
// # Input Parameters
//
// a *NumStrNumSymbolDto
// Pointer to the first NumStrNumSymbolDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// b *NumStrNumSymbolDto
// Pointer to the second NumStrNumSymbolDto object whose
// mutex will be unlocked.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if
// the pointer receiver is nil, if either input object is
// a nil pointer, or if the unlock operation fails.
func (nsSymDtoU030 *numStrNumSymbolDtoUtil030) unlockPairNumStrNumSymbolDtoTypes(
	a *NumStrNumSymbolDto, b *NumStrNumSymbolDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0003000.go",
		"numStrNumSymbolDtoUtil030",
		"unlockPairNumStrNumSymbolDtoTypes()")

	if nsSymDtoU030 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDtoU030", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDtoU030' is 'nil'")
	}

	if a == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrNumSymbolDto) is a nil pointer")
	}

	if b == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrNumSymbolDto) is a nil pointer")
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
