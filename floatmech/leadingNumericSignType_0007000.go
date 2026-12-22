package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// leadingNumericSignTypeUtil070 provides deadlock-free paired
// locking utilities for [LeadingNumericSignType] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type leadingNumericSignTypeUtil070 struct{}

// lockPairLeadingNumericSignTypes acquires the mutexes of two
// distinct [LeadingNumericSignType] objects in a globally
// consistent order so concurrent callers can never deadlock
// against each other.  The lower-addressed object's mutex is
// always acquired first, regardless of which object is the host
// and which is the guest, because a fixed global lock order
// makes deadlock impossible.
//
// This helper must only be called when both pointers are
// non-nil and distinct.  Callers are responsible for verifying
// those conditions before invoking this function.
//
// # Input Parameters
//
// a *LeadingNumericSignType
// Pointer to the first [LeadingNumericSignType] object whose
// mutex will be acquired.  This parameter must be a non-nil
// pointer.
//
// b *LeadingNumericSignType
// Pointer to the second [LeadingNumericSignType] object whose
// mutex will be acquired.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the ordered pair lock operation fails.
func (lnstUtil70 *leadingNumericSignTypeUtil070) lockPairLeadingNumericSignTypes(
	a *LeadingNumericSignType, b *LeadingNumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0007000.go",
		"leadingNumericSignTypeUtil070",
		"lockPairLeadingNumericSignTypes()")

	if lnstUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lnstUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'lnstUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*LeadingNumericSignType) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*LeadingNumericSignType) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).
		lockOrderedFloatMechMutexPair(&a.mu, &b.mu)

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

// unlockPairLeadingNumericSignTypes releases the mutexes
// acquired by the
// [leadingNumericSignTypeUtil070.lockPairLeadingNumericSignTypes]
// helper.  Because Go's [sync.Mutex] is a LIFO stack for
// deferred unlocks, this function is called via defer from the
// methods that acquire the locks, guaranteeing both mutexes
// are released in the reverse order of acquisition.
//
// This helper must only be called after a successful call to
// [leadingNumericSignTypeUtil070.lockPairLeadingNumericSignTypes]
// with the same two object pointers.
//
// # Input Parameters
//
// a *LeadingNumericSignType
// Pointer to the first [LeadingNumericSignType] object whose
// mutex will be released.  This parameter must be a non-nil
// pointer.
//
// b *LeadingNumericSignType
// Pointer to the second [LeadingNumericSignType] object whose
// mutex will be released.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the ordered pair unlock operation fails.
func (lnstUtil70 *leadingNumericSignTypeUtil070) unlockPairLeadingNumericSignTypes(
	a *LeadingNumericSignType, b *LeadingNumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0007000.go",
		"leadingNumericSignTypeUtil070",
		"unlockPairLeadingNumericSignTypes()")

	if lnstUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lnstUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'lnstUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*LeadingNumericSignType) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*LeadingNumericSignType) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).
		unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)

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
