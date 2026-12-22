package floatmech

import (
	"errors"
	"fmt"
	"math/big"
	"math/bits"

	ePref "github.com/MikeAustin71/errpref/v2"
)

const (
	// maxSciExp caps the absolute value of a scientific notation exponent (e.g., 1e10000)
	// to prevent big.Rat.SetString from allocating huge buffers.
	maxSciExp = 10000

	// maxFracDigits caps requested fractional digits to prevent int(reqFracDigits)
	// overflow and excessive memory allocation.
	maxFracDigits = 1_000_000
)

type DecimalFloat struct {
	mu                     orderedFloatMechMutex // Encapsulates sync.Mutex
	val                    *big.Float
	isValid                bool
	targetFractionalDigits uint
	prec                   uint
	mode                   big.RoundingMode
}

// CloneNoError returns a newly created *DecimalFloat object which is
// an exact clone of the host DecimalFloat object. This method
// differs from method CloneOnError() in that this method does not
// return an error.
//
// If errors are encountered, this method returns an invalid clone. A
// cloned instance of Decimal Float in an invalid state will return
// 'false' when evaluated by methods IsValidNoError() and
// IsValidOnError().
//
// The clone's 'val' is a deep copy of the host's 'big.Float',
// created under the host's mutex so concurrent readers and writers
// of the host never observe a partially-copied value. The returned
// clone is a brand-new object owned exclusively by the caller and is
// not locked.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *DecimalFloat
// Pointer to a newly created DecimalFloat object containing
// duplicate member variable values to those in the host DecimalFloat
// object.
//
// Note: If errors were encountered during processing, this
// DecimalFloat object will be returned in an invalid state.
func (df *DecimalFloat) CloneNoError() *DecimalFloat {

	invalidDecFloat := &DecimalFloat{}

	err := new(decimalFloatUtil080).setInvalidDecFloat(invalidDecFloat)

	if err != nil {
		return &DecimalFloat{}
	}

	if df == nil {
		return invalidDecFloat
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	cloned := new(DecimalFloat)

	err = new(decimalFloatUtil060).cloneInto(df, cloned)

	if err != nil {
		return invalidDecFloat
	}

	return cloned
}

// CloneOnError returns a newly created *DecimalFloat object which is an
// exact clone of the host DecimalFloat object.
//
// The clone's 'val' is a deep copy of the host's 'big.Float',
// created under the host's mutex so concurrent readers and
// writers of the host never observe a partially-copied value.
// The returned clone is a brand-new object owned exclusively by
// the caller and is not locked.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *DecimalFloat
// Pointer to a newly created DecimalFloat object containing
// duplicate member variable values to those in the host
// DecimalFloat object.
//
// error
// If errors are encountered during the cloning process, this
// returned error object contains an appropriate error message.
// Otherwise, this return parameter is set to 'nil'.
func (df *DecimalFloat) CloneOnError() (*DecimalFloat, error) {

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"CloneOnError()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return &DecimalFloat{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'df' is a nil pointer")
	}

	df.mu.Lock() // Lock orderedFloatMechMutex object

	defer df.mu.Unlock() // Defer unlocking orderedFloatMechMutex object

	cloned := new(DecimalFloat)

	err := new(decimalFloatUtil060).cloneInto(df, cloned)

	if err != nil {

		// GetErrorFromFunctionCall()
		//
		// func (egc *ErrorGenericFactory) GetErrorFromFunctionCall(
		//    calledFunctionType string,
		//    calledFunction string,
		//    errorContext string,
		//    errorMessage string,
		//    returnedCalledFunctionError error) error
		//
		// Adds error context to errors returned by other
		// Functions.
		return new(DecimalFloat), errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil060",
			"cloneInto(df, cloned)",
			"Copy df (a.k.a. 'source) -> cloned (a.k.a. 'destination')",
			"Copy operation failed",
			err)
	}

	return cloned, nil
}

// CopyIn receives an incoming 'DecimalFloat' object (copySource)
// and copies those structure member variable values into the
// structure member variables of the host, or receiving,
// 'DecimalFloat' object.
//
// # Input Parameters
//
// copySource *DecimalFloat
// Member variable values from this DecimalFloat object will
// be copied into the corresponding member variables of the
// host, or receiving, DecimalFloat object.
//
// # Return Parameters
//
// err error
// If this method completes successfully, this error parameter is set
// to 'nil'. Otherwise, it is configured with an appropriate error
// message.
func (df *DecimalFloat) CopyIn(copySource *DecimalFloat) (err error) {

	err = nil

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"CopyIn()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'df' is a nil pointer")
	}

	if copySource == nil {

		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copySource == nil",
			"",
			"",
			"",
			"copySource is a nil pointer",
			"Error: Input parameter 'copySource' is a nil pointer")
	}

	// Host Decimal Float Object and 'copyDestination' object are
	// the same object.
	if copySource == df {
		// err = nil
		return err
	}

	lockFuncPtr := new(decimalFloatUtil070)

	// Lock both Host and 'copySource' orderedFloatMechMutex
	// objects in proper sequence.
	err2 := lockFuncPtr.lockPairDecimalFloatTypes(df, copySource)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil100",
			"lockPairDecimalFloatTypes((df, copySource)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		// Defer unlocking of both Host and 'copySource'
		// orderedFloatMechMutex objects. The object pair
		// will be unlocked in proper sequence on exit.
		unlockErr = lockFuncPtr.unlockPairDecimalFloatTypes(df, copySource)

		err = errors.Join(err, unlockErr)

	}()

	// Perform the copy operation. 'copySource' will be
	// validated by 'cloneInto()'.
	err2 = new(decimalFloatUtil060).cloneInto(copySource, df)

	if err2 != nil {

		// GetErrorFromFunctionCall()
		//
		// func (egc *ErrorGenericFactory) GetErrorFromFunctionCall(
		//    calledFunctionType string,
		//    calledFunction string,
		//    errorContext string,
		//    errorMessage string,
		//    returnedCalledFunctionError error) error
		//
		// Adds error context to errors returned by other
		// Functions.
		err = errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil060",
			"cloneInto(copySource, df)",
			"Copy copySource -> df (a.k.a. Copy Destination)",
			"Copy operation failed",
			err2)
	}

	return err
}

// CopyOut receives an outgoing 'DecimalFloat' object (copyDestination)
// and copies the host Decimal structure member variable values into
// the structure member variables of this copyDestination 'DecimalFloat'
// object.
//
// # Input Parameters
//
// copyDestination *DecimalFloat
// Member variable values from the host (source) DecimalFloat
// object will be copied into corresponding member variables
// of the copyDestination DecimalFloat object.
//
// # Return Parameters
//
// err error
// If this method completes successfully, this error parameter is set
// to 'nil'. Otherwise, it is configured with an appropriate error
// message.
func (df *DecimalFloat) CopyOut(copyDestination *DecimalFloat) (err error) {

	err = nil

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimal_0001000.go",
		"DecimalFloat",
		"CopyOut()")

	if df == nil {

		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for nil pointers
		// passed as Function input parameters.
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'df' is a nil pointer")

	}

	if copyDestination == nil {

		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copyDestination == nil",
			"",
			"",
			"",
			"copyDestination is a nil pointer",
			"Error: Input parameter 'copyDestination' is a nil pointer")
	}

	// Host Decimal Float Object and 'copyDestination' object are
	// the same object.
	if copyDestination == df {
		// err = nil
		return err
	}

	lockFuncPtr := new(decimalFloatUtil070)

	// Lock both Host and 'copySource' orderedFloatMechMutex
	// objects in proper sequence.
	err2 := lockFuncPtr.lockPairDecimalFloatTypes(df, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil100",
			"lockPairDecimalFloatTypes((df, copySource)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		// Defer unlocking of both Host and 'copyDestination'
		// orderedFloatMechMutex objects. The object pair
		// will be unlocked in proper sequence on exit.
		unlockErr = lockFuncPtr.unlockPairDecimalFloatTypes(df, copyDestination)

		err = errors.Join(err, unlockErr)

	}()

	// Perform the copy operation. 'df' (copy source) will
	// be validated by 'cloneInto()'.
	err2 = new(decimalFloatUtil060).cloneInto(df, copyDestination)

	if err2 != nil {

		// GetErrorFromFunctionCall()
		//
		// func (egc *ErrorGenericFactory) GetErrorFromFunctionCall(
		//    calledFunctionType string,
		//    calledFunction string,
		//    errorContext string,
		//    errorMessage string,
		//    returnedCalledFunctionError error) error
		//
		// Adds error context to errors returned by other
		// Functions.
		err = errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil060",
			"cloneInto(df, copyDestination)",
			"Copy df (a.k.a. 'source) -> copyDestination",
			"Copy operation failed",
			err2)
	}

	return err
}

// IsValidNoError reports whether the host DecimalFloat object is in
// a valid state.
//
// If the host DecimalFloat object evaluates as 'valid', it is:
//
//   - Properly initialized
//
//   - Contains a valid floating point value
//
//   - Contains a floating point value which is NOT equal to plus
//     or minus infinity.
//
//   - Contains valid values for internal member variables
//     'targetFractionalDigits', 'precision' and rounding 'mode'.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' when the host Decimal Float object is in a valid state.
func (df *DecimalFloat) IsValidNoError() bool {

	if df == nil {
		return false
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	isValid, err := new(decimalFloatUtil100).isValidOnErrorDecimalFloat(
		df)

	if err != nil || !isValid {
		return false
	}

	return true
}

// IsValidOnError reports whether the host DecimalFloat object is in
// a valid state. This method differs from method IsValidNoError() in
// that this method returns a boolean value of 'false' plus an error
// identifying the defect which triggered the invalid status.
//
// If the host DecimalFloat object evaluates as 'valid', it is:
//
//   - Properly initialized
//
//   - Contains a valid floating point value
//
//   - Contains a floating point value which is NOT equal to plus
//     or minus infinity.
//
//   - Contains valid values for 'targetFractionalDigits', precision
//     and rounding 'mode'.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' when the host Decimal Float object is in a valid state.
//
// error
// If the host Decimal Float object evaluates as 'invalid', an error
// message is returned identifying the underlying defect.
//
// Otherwise, if the host Decimal Float object evaluates as 'valid',
// this return parameter is set to 'nil'.
func (df *DecimalFloat) IsValidOnError() (bool, error) {

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"NewFromFloatNumStr()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'd' is a nil pointer")
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	return new(decimalFloatUtil100).isValidOnErrorDecimalFloat(
		df)
}

// NewFromFloatNumStr constructs an immutable DecimalFloat object
// sized to preserve at least targetFractionalDigits decimal places
// to the right of the decimal point in the encapsulated big.Float
// floating point numerical value.
//
// The input number string value is padded with a fixed number of
// trailing '0' fractional digit characters prior to parsing, thereby
// raising the parsed value's magnitude so that the derived working
// floating point precision retains the requested number of
// fractional digits.
//
// # Input Parameters
//
// floatNumStr string
// A floating point numeric string value used to construct the
// returned DecimalFloat object. This number string must include a
// decimal point ('.') separating integer numerical digits from
// fractional numerical digits. Number strings which do NOT include a
// decimal point character will be treated as pure integer numerical
// values.
//
// If 'floatNumStr' is an empty string, an error is returned.
//
// targetFractionalDigits uint
// Number of base-10 fractional digits to be preserved by the
// constructed Decimal Float object.
//
// mode big.RoundingMode
// Rounding mode applied when the parsed value is rounded to
// the working precision.
//
// # Return Parameters
//
// *DecimalFloat
// Pointer to the newly constructed DecimalFloat object
// encapsulating the floating point numerical value calculated
// from the input parameters.
//
// error
// If processing errors are encountered, this returned
// error object contains a descriptive error message.
func (df *DecimalFloat) NewFromFloatNumStr(
	floatNumStr string,
	targetFractionalDigits uint,
	mode big.RoundingMode) (*DecimalFloat, error) {

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"NewFromFloatNumStr()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return &DecimalFloat{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'd' is a nil pointer")
	}

	// Mutex Locking Removed - No df fields are accessed by this method.
	// Locking serves no useful purpose.

	if targetFractionalDigits > maxFracDigits {

		return &DecimalFloat{},
			errGenericCfg.GetErrorNativeToFunction(
				fmt.Sprintf("targetFractionalDigits= %v", targetFractionalDigits),
				"",
				"",
				"",
				"Input parameter 'targetFractionalDigits' exceeds maximum allowed value.",
				fmt.Sprintf("ERROR: targetFractionalDigits (%d) exceeds maximum allowed (%d)",
					targetFractionalDigits, maxFracDigits))
	}

	numValueType, err := new(decimalFloatUtil040).validateFloatNumStr(
		floatNumStr)

	if err != nil {

		// GetErrorFromFunctionCall()
		//
		// func (egc *ErrorGenericFactory) GetErrorFromFunctionCall(
		//    calledFunctionType string,
		//    calledFunction string,
		//    errorContext string,
		//    errorMessage string,
		//    returnedCalledFunctionError error) error
		//
		// Adds error context to errors returned by other
		// Functions.
		return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
			"numStrConstructorMechanics",
			"constructFromNumStr()",
			"",
			"",
			err)
	}

	if numValueType == IntegerValueState {

		numValueType = FloatingPointValueState

	}

	if numValueType == FloatingPointValueState {

		numStrStatus, err := new(numStrFloatHelperUtil020).analyzeNumStrFloat(floatNumStr)

		if err != nil {

			return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatHelperUtil020",
				"analyzeNumStrFloat()",
				"",
				"",
				err)
		}

		decFloat, err := new(decimalFloatUtil050).getDecFloatFromNumStrDto(
			numStrStatus,
			targetFractionalDigits,
			mode)

		if err != nil {

			return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
				"decimalFloatUtil050",
				"getDecFloatFromNumStrDto()",
				"",
				"",
				err)
		}

		return decFloat, nil
	}

	if numValueType != ScientificNotationValueState {

		return &DecimalFloat{},
			errGenericCfg.GetErrorNativeToFunction(
				"if numValueType != ScientificNotationValueState",
				"",
				"",
				"",
				fmt.Sprintf("floatNumStr = %s", floatNumStr),
				"Error: 'floatNumStr' did NOT qualify as an 'Integer',\n"+
					"'Floating Point' or Scientific Notation value!")

	}

	// TODO Add Scientific Notation Handling
	return &DecimalFloat{}, errGenericCfg.GetErrorNativeToFunction(
		"",
		"",
		"",
		"",
		"",
		"We currently have no way to calculate Scientific Notation Types")
}

// SetTargetFractionalDigits sets the internal DecimalFloat member
// variable 'targetFractionalDigits'. This 'uint' value is used to
// control the number of fractional digits to the right of the
// decimal point maintained by the DecimalFloat floating point
// numerical value.
//
// # Input Parameters
//
// targetFractionalDigits uint
// The number of fractional digits of accuracy that will be
// maintained an output on demand by the host DecimalFloat
// object.
//
// # Return Parameters
//
// error
// If no processing errors are encountered, this return parameter
// will be set to nil.
func (df *DecimalFloat) SetTargetFractionalDigits(targetFractionalDigits uint) error {

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"SetTargetFractionalDigits()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'd' is a nil pointer")
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	if targetFractionalDigits > maxFracDigits {

		return errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("targetFractionalDigits= %v", targetFractionalDigits),
			"",
			"",
			"",
			"Input parameter 'targetFractionalDigits' exceeds maximum allowed value.",
			fmt.Sprintf("ERROR: targetFractionalDigits (%d) exceeds maximum allowed (%d)",
				targetFractionalDigits, maxFracDigits))
	}

	df.targetFractionalDigits = targetFractionalDigits

	return nil
}

// PowDecimal raises baseStr to a non-negative integer exponent (exp)
// and returns:
// 1. A fixed-point decimal string rounded to reqFracDigits
// fractional places.
//
// 2. A high-precision *big.Float representing that exact rounded
// result.
//
// Special Cases:
//   - Any valid base raised to exp == 0 (including "0"^0 and "-2.5"^0)
//     returns 1.
//   - exp == 1 performs direct rational rounding without an
//     exponentiation loop.
//   - Moderate inputs (exp <= 250 and reqFracDigits <= 1000) use exact
//     [big.Rat] arithmetic; larger inputs automatically switch to
//     guard-buffered [big.Float] exponentiation by squaring.
//
// # Input Parameters
//
// baseStr string
// Input Format Requirements (baseStr):
// baseStr must be a non-empty base-10 decimal or scientific notation string with no
// whitespace, underscores ('_'), or fraction slashes ('/').
//
// Allowable scientific notation strings follow the structure:
//
// [Sign][Mantissa][ExponentMarker][ExponentSign][ExponentDigits]
// Where:
//   - Sign (optional): '+' or '-' at index 0 only.
//   - Mantissa (required): Base-10 digits ('0'-'9') with at most one decimal point
//     ('.'). Leading or trailing decimal points (e.g., ".5" or "5.") are permitted.
//   - ExponentMarker (required for scientific notation): 'e' or 'E'.
//   - ExponentSign (optional): '+' or '-' immediately following 'e' or 'E'.
//   - ExponentDigits (required): Base-10 integer digits representing a signed
//     exponent within [-maxSciExp, maxSciExp] ([-10000, 10000]).
//
// Valid Examples:
// "-2.5", "0", "-1.25e-10", "2.5E+4", ".5e-3", "1e10000"
//
// Invalid Examples:
// " -2.5"      (leading/trailing whitespace)
// "1_000.5e2"  (underscore separators)
// "1/3"        (rational fraction slash)
// "12-3.4e5"   (minus sign not at index 0)
// "1.25e1-0"   (exponent minus sign not immediately after 'e'/'E')
// "1e10001"    (exponent exceeds [-maxSciExp, maxSciExp])
//
// # Return Parameters
//
// error
// Returns an error if baseStr violates the format or exponent bounds above, or if
// reqFracDigits exceeds maxFracDigits (1,000,000).
func (df *DecimalFloat) PowDecimal(
	baseStr string, exp uint, reqFracDigits uint) (string, *big.Float, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"floatmech/decimalFloat_0001000.go", // sourceFile
		"DecimalFloat",                      // parentType (leave "" if none)
		"PowDecimal()")                      // thisFunction

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return "", big.NewFloat(0), errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'df' is a nil pointer")
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	if reqFracDigits > maxFracDigits {

		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				fmt.Sprintf("reqFracDigits= %v", reqFracDigits),
				"",
				"",
				"",
				"Input parameter 'reqFracDigits' exceeds maximum allowed value.",
				fmt.Sprintf("ERROR: reqFracDigits (%d) exceeds maximum allowed (%d)", reqFracDigits, maxFracDigits))
	}

	if err := new(decimalFloatUtil020).validateBaseFormat(baseStr); err != nil {

		return "", big.NewFloat(0), errGenericCfg.GetErrorFromFunctionCall(
			"",
			"validateBaseFormat(baseStr)",
			fmt.Sprintf("baseStr: %s", baseStr),
			"",
			err)
	}

	dfUtil030 := new(decimalFloatUtil030)

	// Fast path: exp == 0 (includes 0^0 = 1 and (-x)^0 = 1)
	if exp == 0 {

		if _, ok := new(big.Rat).SetString(baseStr); !ok {

			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'baseStr' = %v", baseStr),
					fmt.Sprintf("new(big.Rat).SetString(baseStr) returned 'ok' == false"))
		}

		ratOne := big.NewRat(1, 1)

		resStr := ratOne.FloatString(int(reqFracDigits))

		resFloat, ok := new(big.Float).SetPrec(dfUtil030.calcBits(1, reqFracDigits, 1)).SetString(resStr)

		if !ok {

			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'resStr' = %v", resStr),
					fmt.Sprintf("new(big.Float).SetPrec(calcBits(1, reqFracDigits, 1)).SetString(resStr) returned 'ok' == false"))

		}

		return resStr, resFloat, nil
	}

	// Fast path: exp == 1 (exact rounding with no multiplication loop)
	if exp == 1 {

		baseRat, ok := new(big.Rat).SetString(baseStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'baseStr' = %v", baseStr),
					fmt.Sprintf("new(big.Rat).SetString(baseStr) returned 'ok' == false"))
		}

		resStr := baseRat.FloatString(int(reqFracDigits))

		finalPrec := dfUtil030.calcBits(uint(baseRat.Num().BitLen()), reqFracDigits, 1)

		resFloat, ok := new(big.Float).SetPrec(finalPrec).SetString(resStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'resStr' = %v", resStr),
					fmt.Sprintf("new(big.Float).SetPrec(finalPrec).SetString(resStr) returned 'ok' == false"))
		}

		return resStr, resFloat, nil
	}

	// TIER 1: Exact Rational Math for moderate exponents & fractional precision
	// exp <= 250 && reqFracDigits <= 1000
	if exp <= 250 && reqFracDigits <= 1000 {

		baseRat, ok := new(big.Rat).SetString(baseStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'baseStr' = %v", baseStr),
					fmt.Sprintf("new(big.Rat).SetString(baseStr) returned 'ok' == false"))
		}

		resRat := dfUtil030.powRat(baseRat, exp)

		resStr := resRat.FloatString(int(reqFracDigits))

		finalPrec := dfUtil030.calcBits(uint(resRat.Num().BitLen()), reqFracDigits, 1)

		resFloat, ok := new(big.Float).SetPrec(finalPrec).SetString(resStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'resStr' = %v", resStr),
					fmt.Sprintf("new(big.Float).SetPrec(finalPrec).SetString(resStr) returned 'ok' == false"))
		}

		return resStr, resFloat, nil
	}

	// TIER 2: Guard-buffered big.Float for large exponents
	// (exponent value >250) or reqFracDigits > 1,000 fractional digits
	coarse, ok := new(big.Float).SetPrec(64).SetString(baseStr)

	if !ok {
		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				"'ok' == false",
				"",
				"",
				"",
				fmt.Sprintf("'baseStr' = %v", baseStr),
				fmt.Sprintf("new(big.Float).SetPrec(64).SetString(baseStr) returned 'ok' == false"))
	}

	// Estimate integer bits needed using absolute magnitude with overflow protection
	var mant big.Float

	binExp := coarse.MantExp(&mant)

	var estIntBits uint64

	if binExp > 0 {

		hi, lo := bits.Mul64(uint64(binExp), uint64(exp))

		if hi != 0 {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'hi' != 0",
					"",
					"",
					"",
					fmt.Sprintf("'binExp' = %v, 'exp' = %v", binExp, exp),
					"result magnitude overflows precision limits")
		}

		estIntBits = lo
	}

	workPrec, err := dfUtil030.calcBitsSafe(estIntBits, reqFracDigits, exp)

	if err != nil {
		return "", big.NewFloat(0), err
	}

	baseFloat, ok := new(big.Float).SetPrec(workPrec).SetString(baseStr)

	if !ok {
		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				"'ok' == false",
				"",
				"",
				"",
				fmt.Sprintf("'baseStr' = %v", baseStr),
				fmt.Sprintf("new(big.Float).SetPrec(workPrec).SetString(baseStr) returned 'ok' == false"))
	}

	resFloat := dfUtil030.powFloat(baseFloat, exp, workPrec)

	resStr := resFloat.Text('f', int(reqFracDigits))

	// Re-parse the formatted string so the returned big.Float matches resStr
	finalFloat, ok := new(big.Float).SetPrec(workPrec).SetString(resStr)

	if !ok {
		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				"'ok' == false",
				"",
				"",
				"",
				fmt.Sprintf("'resStr' = %v", resStr),
				"SetString(resStr) - result magnitude overflows precision limits")
	}

	return resStr, finalFloat, nil
}

// String returns a base-10 fixed-point string representation of
// the host DecimalFloat object's 'big.Float' value.
//
// The result is rendered at the host's
// 'targetFractionalDigits' fractional digit count.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Base-10 fixed-point decimal string of the host value, or
// an empty string when the host is a nil pointer.
func (df *DecimalFloat) String() string {

	if df == nil {
		return ""
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	if df.val == nil {
		return "0"
	}

	if !df.isValid {
		return "INVALID"
	}

	if df.val.IsInf() {
		return df.val.String()
	}

	return df.val.Text('f', int(df.targetFractionalDigits))
}
