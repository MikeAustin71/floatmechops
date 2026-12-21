package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type decimalFloatUtil070 struct{}

func (decFloatU070 *decimalFloatUtil070) lockPairDecimalFloatTypes(
	a *DecimalFloat, b *DecimalFloat) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0010000.go",
		"decimalFloatUtil100",
		"lockPairDecimalFloatTypes()")

	if decFloatU070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloatU100", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decFloatU100' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*DecimalFloat) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*DecimalFloat) is a nil pointer")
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
// decimalFloatUtil070.lockPairDecimalFloatTypes() helper.  Because
// Go's sync.Mutex is a LIFO stack for deferred unlocks, this
// function is called via defer from the methods that acquire the
// locks, guaranteeing both mutexes are released in the reverse order
// of acquisition.
//
// This helper must only be called after a successful call to
// decimalFloatUtil070.lockPairDecimalFloatTypes() with the same two
// object pointers.
//
// # Input Parameters
//
// a *DecimalFloat
// Pointer to an instance of Decimal Float. The orderedFloatMechMutex
// object, a.mu, will be unlocked in the proper sequence with b.mu.
//
// b *DecimalFloat
// Pointer to an instance of Decimal Float. The orderedFloatMechMutex
// object, b.mu, will be unlocked in the proper sequence with a.mu.
//
// # Return Parameters
//
// error
// Set to 'nil' if the method completes successfully and no error
// conditions are encountered. Otherwise, this parameter returns
// an 'error' object encapsulating an appropriate error message.
func (decFloatU070 *decimalFloatUtil070) unlockPairDecimalFloatTypes(
	a *DecimalFloat, b *DecimalFloat) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0010000.go",
		"decimalFloatUtil100",
		"unlockPairDecimalFloatTypes()")

	if decFloatU070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloatU100", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decFloatU100' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*DecimalFloat) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*DecimalFloat) is a nil pointer")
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
