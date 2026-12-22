package floatmech

import (
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalFloatUtil090 struct{}

// setValidZeroDecFloat receives an instance of DecimalFloat and
// proceeds to configure that object with a value of zero and
// returns the object qualifying as a valid Decimal Float object.
//
// This method therefore sets input parameter 'decFloat' to a value
// of zero with 256-bits of precision. 'mode' is set to
// 'big.ToNearestEven'.
//
// When returned, 'decFloat' is configured as a valid DecimalFloat
// object.
//
// # Input parameters
//
// decFloat *DecimalFloat
// A pointer to a *DecimalFloat object. If this  input parameter is
// a 'nil' pointer, an error is returned.
//
// # Return Parameters
//
// error
// If errors are encountered during processing an appropriate error
// message is returned. Otherwise, this return parameter is set to
// 'nil' signaling there were no errors identified.
func (decFloatU090 *decimalFloatUtil090) setValidZeroDecFloat(decFloat *DecimalFloat) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimal_0009000.go",
		"decimalFloatUtil090",
		"setValidZeroDecFloat()")

	if decFloatU090 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloatU090 == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'decFloatU090' is a nil pointer")
	}

	if decFloat == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloat == nil",
			"",
			"",
			"",
			"'decFloat' is nil",
			"Error: Input parameter 'decFloat' is a nil pointer")
	}

	decFloat.mode = big.ToNearestEven

	decFloat.val = new(big.Float).SetMode(big.ToNearestEven).SetPrec(256)

	decFloat.isValid = true

	return nil
}
