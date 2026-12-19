package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumericSignType
//
// Represents the sign of a numeric value as Negative, Zero, or Positive.
type NumericSignType int

// NegativeSignValue, ZeroValue, PositiveSignValue
//
// Enumerated constants representing the possible sign states of a numeric value.
const (
	InvalidNumericSignType NumericSignType = iota
	NegativeSignValue
	PositiveSignValue
)

// NumericSignTypeNames
//
// Maps NumericSignType values to their string representations.
var NumericSignTypeNames = [...]string{
	"Invalid Numeric Sign Type",
	"Negative",
	"Positive",
}

// AreEqual reports whether the host NumericSignType value and
// the guest NumericSignType value hold the same sign state.
//
// # Input Parameters
//
// guestValue *NumericSignType
// The guest value whose sign state is compared to that of the
// host value for equality.
//
// # Return Parameters
//
// bool
//
// Returns true if both sign values are equal, otherwise false.
func (nst *NumericSignType) AreEqual(guestValue *NumericSignType) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0001000.go",
		"NumericSignType",
		"AreEqual()")

	if nst == nil {
		return false,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nst", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	if int(*nst) == int(*guestValue) {
		return true, nil
	}

	return false, nil
}

// CloneNoError returns a new NumericSignType pointer containing a copy
// of the receiver's value.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericSignType
// Returns a pointer to a new NumericSignType value copied from
// the receiver. If the receiver is nil, returns a pointer to
// InvalidNumericSignType.
func (nst *NumericSignType) CloneNoError() *NumericSignType {

	var numSignType NumericSignType

	if nst == nil {

		numSignType = InvalidNumericSignType

		return &numSignType
	}

	numSignType = *nst

	return &numSignType
}

// CopyIn receives an incoming NumericSignType object
// (sourceNumSignType)	and copies its value into the host, or
// receiving, NumericSignType object.
//
// # Input Parameters
//
// sourceNumSignType *NumericSignType
// Value from this NumericSignType object will be copied into
// the host, or receiving, NumericSignType object.
//
// # Return Parameters
//
// error
// Returns nil on success, or an error if the receiver or input
// parameter is a nil pointer.
func (nst *NumericSignType) CopyIn(sourceNumSignType *NumericSignType) error {

	if nst == nil {
		return errors.New("host NumericSignType.CopyIn() has nil pointer receiver")
	}

	if sourceNumSignType == nil {
		return errors.New("input parameter sourceNumSignType is a nil pointer")
	}

	*nst = *sourceNumSignType

	return nil
}

// CopyOut copies the host NumericSignType value into the value
// of the destination NumericSignType object.
//
// # Input Parameters
//
// destinationNumSignType *NumericSignType
// The host NumericSignType value will be copied into the value
// of that destination NumericSignType object.
//
// # Return Parameters
//
// error
// Returns nil on success, or an error if the receiver or that
// input parameter is a nil pointer.
func (nst *NumericSignType) CopyOut(destinationNumSignType *NumericSignType) error {

	if nst == nil {
		return errors.New("host NumericSignType CopyOut() has nil pointer receiver")
	}

	if destinationNumSignType == nil {
		return errors.New("error: Input parameter destinationNumSignType is nil pointer")
	}

	*destinationNumSignType = *nst

	return nil
}

// IsNegative
//
// Returns true if the NumericSignType value is NegativeSignValue.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
//
//	Returns true if the value is NegativeValue, otherwise false.
func (nst *NumericSignType) IsNegative() bool {

	if nst == nil {
		return false
	}

	if *nst == NegativeSignValue {
		return true
	}

	return false
}

// IsPositive
//
// Returns true if the NumericSignType value is PositiveSignValue.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
//
//	Returns true if the value is PositiveValue, otherwise false.
func (nst *NumericSignType) IsPositive() bool {

	if nst == nil {
		return false
	}

	if *nst == PositiveSignValue {
		return true
	}

	return false
}

// IsValidNoError
//
// Returns true if the NumericSignType value is NegativeSignValue or
// PositiveSignValue.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
//
//	Returns true if the value is a valid sign state, otherwise false.
func (nst *NumericSignType) IsValidNoError() bool {

	if nst == nil {
		return false
	}

	switch *nst {

	case NegativeSignValue:
		return true

	case PositiveSignValue:
		return true

	default:
		return false
	}

}

// NewNumericSignType creates and returns a new NumericSignType
// value initialized to InvalidNumericSignType.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumericSignType
//
// Returns a pointer to a new NumericSignType value that is
// initialized to InvalidNumericSignType.
func (nst *NumericSignType) NewNumericSignType() *NumericSignType {

	var numSignType NumericSignType

	numSignType = InvalidNumericSignType

	return &numSignType
}

// SetInvalidNumericSign
//
// Sets the NumericSignType value to InvalidNumericSignType.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// None
func (nst *NumericSignType) SetInvalidNumericSign() {

	if nst == nil {
		return
	}

	*nst = InvalidNumericSignType
}

// SetNegative
//
// Sets the NumericSignType value to NegativeSignValue.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// None
func (nst *NumericSignType) SetNegative() {

	if nst == nil {
		return
	}

	*nst = NegativeSignValue
}

// SetPositive
//
// Sets the NumericSignType value to PositiveSignValue.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// None
func (nst *NumericSignType) SetPositive() {

	if nst == nil {
		return
	}

	*nst = PositiveSignValue
}

// String
//
// Returns the string representation of the NumericSignType value.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// string
//
//	Returns the string representation of the NumericSignType value.
func (nst *NumericSignType) String() string {

	if nst == nil {
		return "None - INVALID"
	}

	switch *nst {

	case 1:
		return "Negative"

	case 2:
		return "Positive"

	default:
		return "None - INVALID"

	}
}
