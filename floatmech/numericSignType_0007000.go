package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type numericSignTypeUtil070 struct{}

// lockPairNumericSignTypes acquires the mutexes of two distinct
// NumericSignType objects in a globally consistent order so
// concurrent callers can never deadlock against each other.  The
// lower-addressed object's mutex is always acquired first,
// regardless of which object is the host and which is the guest,
// because a fixed global lock order makes deadlock impossible.
//
// This helper must only be called when both pointers are
// non-nil and distinct.  Callers are responsible for verifying
// those conditions before invoking this function.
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

// unlockPairNumericSignTypes releases the mutexes acquired by the
// numericSignTypeUtil070.lockPairNumericSignTypes() helper.  Because
// Go's sync.Mutex is a LIFO stack for deferred unlocks, this
// function is called via defer from the methods that acquire the
// locks, guaranteeing both mutexes are released in the reverse order
// of acquisition.
//
// This helper must only be called after a successful call to
// numericSignTypeUtil070.lockPairNumericSignTypes() with the same two
// object pointers.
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
