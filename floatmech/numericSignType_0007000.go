package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numericSignTypeUtil070 provides deadlock-free paired locking
// utilities for [NumericSignType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type numericSignTypeUtil070 struct{}

// lockPairNumericSignTypes acquires the mutexes of two distinct
// [NumericSignType] objects in a globally consistent order so
// concurrent callers can never deadlock against each other.  The
// mutex with the lower lockID() is always acquired first,
// regardless of which object is the host and which is the guest,
// because a fixed global lock order makes deadlock impossible.
//
// This helper must only be called when both pointers are
// non-nil and distinct.  Callers are responsible for verifying
// those conditions before invoking this function.
//
// # Input Parameters
//
// a *NumericSignType
// Pointer to the first [NumericSignType] object whose mutex
// will be acquired.  This parameter must be a non-nil pointer.
//
// b *NumericSignType
// Pointer to the second [NumericSignType] object whose mutex
// will be acquired.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the ordered pair lock operation fails.
func (nstUtil70 *numericSignTypeUtil070) lockPairNumericSignTypes(
	a *NumericSignType, b *NumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0007000.go",
		"numericSignTypeUtil070",
		"lockPairNumericSignTypes()")

	if nstUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nstUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumericSignType) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumericSignType) is a nil pointer")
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

// unlockPairNumericSignTypes releases the mutexes acquired by
// the [numericSignTypeUtil070.lockPairNumericSignTypes] helper.
// Because Go's [sync.Mutex] is a LIFO stack for deferred
// unlocks, this function is called via defer from the methods
// that acquire the locks, guaranteeing both mutexes are
// released in the reverse order of acquisition.
//
// This helper must only be called after a successful call to
// [numericSignTypeUtil070.lockPairNumericSignTypes] with the
// same two object pointers.
//
// # Input Parameters
//
// a *NumericSignType
// Pointer to the first [NumericSignType] object whose mutex
// will be released.  This parameter must be a non-nil pointer.
//
// b *NumericSignType
// Pointer to the second [NumericSignType] object whose mutex
// will be released.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the ordered pair unlock operation fails.
func (nstUtil70 *numericSignTypeUtil070) unlockPairNumericSignTypes(
	a *NumericSignType, b *NumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0007000.go",
		"numericSignTypeUtil070",
		"unlockPairNumericSignTypes()")

	if nstUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nstUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumericSignType) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumericSignType) is a nil pointer")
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
