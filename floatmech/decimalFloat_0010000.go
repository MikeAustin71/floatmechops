package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalFloatUtil100 struct{}

// isValidOnErrorDecimalFloat performs validation tests on a single
// DecimalFloat object passed as input parameter 'decFloat'.
//
// If the DecimalFloat object is invalid, a value of 'false' and an
// error message describing the defect are returned.
//
// If the DecimalFloat object is valid, a values of 'true' and 'nil'
// are returned.
//
// Input Parameters
// ----------------
//
// decFloat *DecimalFloat
// A pointer to a DecimalFloat object. This object will be subjected
// to testing to determine if it is valid or invalid.
//
// Return Parameters
// -----------------
//
// bool
// If input parameter 'decFloat' evaluates as a valid DecimalFloat
// object, a boolean value of 'true' is returned. Otherwise, a value
// of false is returned.
//
// error
// If input parameter 'decFloat' evaluates as a valid DecimalFloat
// object, the error return will be set to nil. If 'decFloat' is
// invalid, this returned error object will contain an error message
// describing the defect.
func (decFloatU100 *decimalFloatUtil100) isValidOnErrorDecimalFloat(decFloat *DecimalFloat) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0010000.go",
		"decimalFloatUtil100",
		"isValidDecimalFloat()")

	if decFloatU100 == nil {

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloatU070 == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'decFloatU070' is a nil pointer")

	}

	if decFloat == nil {

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloat == nil",
			"",
			"",
			"",
			"'decFloat' is nil",
			"Error: Input parameter 'decFloat' is a nil pointer")
	}

	if decFloat.isValid == false {

		return false, errGenericCfg.GetErrorNativeToFunction(
			"decFloat.isValid == false",
			"", "", "",
			"'decFloat' has NOT been properly initialized.",
			"Error: 'decFloat' DecimalFloat object is uninitialized and invalid")

	}

	if decFloat.val == nil {

		decFloat.isValid = false

		return false, errGenericCfg.GetErrorNativeToFunction(
			"decFloat.val == nil",
			"", "", "",
			"'decFloat.val' is a nil pointer.\n"+
				"This signals the Decimal Float object is uninitialized",
			"Error: 'decFloat' DecimalFloat object is uninitialized and invalid")

	}

	if decFloat.val.IsInf() {

		decFloat.isValid = false

		return false, errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("decFloat.val = %s", decFloat.val.String()),
			"", "", "",
			"'decFloat.val' = Infinity.\n",
			"Error: 'decFloat' has a value of 'Infinity' and is invalid")
	}

	return true, nil
}
