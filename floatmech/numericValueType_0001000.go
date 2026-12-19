package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumericValueType
//
// Represents the fundamental kind of numeric value as either
// IntegerValue or FloatingPointValue.
type NumericValueType int

// IntegerValue, FloatingPointValue
//
// Enumerated constants representing the possible kinds of a
// numeric value.
const (
	InvalidNumericValueType NumericValueType = iota
	IntegerValue
	FloatingPointValue
	FractionPartValue
	ScientificNotationValue
)

// NumericValueTypeNames
//
// Maps NumericValueType values to their string representations.
// Index 0 represents the uninitialized / invalid state.
var NumericValueTypeNames = [...]string{
	"InvalidNumericValueType",
	"IntegerValue",
	"FloatingPointValue",
	"FractionPartValue",
	"ScientificNotation",
}

func (nvt *NumericValueType) AreEqual(guestValue *NumericValueType) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"AreEqual()")

	if nvt == nil {
		return false,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nvt", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver 'nvt' is 'nil'")
	}

	// TODO
	// After the refactor and upgrade place locks here:
	//
	// 	nvt.mu.Lock()
	//
	//	defer nvt.mu.Unlock()

	if guestValue == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"guestValue", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'guestValue' is a nil pointer")
	}

	if *nvt == *guestValue {
		return true, nil
	}

	return false, nil
}

// CloneNoError
//
// Returns a new NumericValueType pointer holding the same value as
// the host NumericValueType object.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericValueType
//
// Returns a new NumericValueType pointer. This NumericValueType
// object holding the same value as the host NumericValueType.
func (nvt *NumericValueType) CloneNoError() *NumericValueType {

	if nvt == nil {
		return new(NumericValueType)
	}

	var newNumericValueType NumericValueType

	newNumericValueType = *nvt

	return &newNumericValueType
}

// CopyIn
//
// Sets the receiver to the value held by sourceNumValueType.
//
// Input Parameters
// ----------------
//
// sourceNumValueType *NumericValueType
//
//	The source value to copy into the receiver.
//
// Return Parameters
// -----------------
//
// error
//
//	Returns an error if the receiver is nil, otherwise nil.
func (nvt *NumericValueType) CopyIn(sourceNumValueType *NumericValueType) error {

	if nvt == nil {
		return errors.New("NumericValueType NumericValueType CopyIn() pointer receiver is nil")
	}

	*nvt = *sourceNumValueType

	return nil
}

// CopyOut
//
// Copies the value of the receiver into destinationNumValueType.
//
// Input Parameters
// ----------------
//
// destinationNumValueType *NumericValueType
//
//	The destination to receive the receiver's value.
//
// Return Parameters
// -----------------
//
// error
//
//	Returns an error if the receiver is nil, otherwise nil.
func (nvt *NumericValueType) CopyOut(destinationNumValueType *NumericValueType) error {

	if nvt == nil {
		return errors.New("NumericValueType CopyOut() pointer receiver is nil")
	}

	*destinationNumValueType = *nvt

	return nil
}

// IsFloatingPoint
//
// Returns true if the NumericValueType value is FloatingPointValue.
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
//	Returns true if the value is FloatingPointValue, otherwise false.
func (nvt *NumericValueType) IsFloatingPoint() bool {

	if nvt == nil {
		return false
	}

	if *nvt == FloatingPointValue {
		return true
	}

	return false
}

// IsFractionPartValue
//
// Returns true if the NumericValueType value is FractionPartValue.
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
//	Returns true if the value is FractionPartValue, otherwise false.
func (nvt *NumericValueType) IsFractionPartValue() bool {

	if nvt == nil {
		return false
	}

	if *nvt == FractionPartValue {
		return true
	}

	return false
}

// IsInteger
//
// Returns true if the NumericValueType value is IntegerValue.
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
//	Returns true if the value is IntegerValue, otherwise false.
func (nvt *NumericValueType) IsInteger() bool {

	if nvt == nil {
		return false
	}

	if *nvt == IntegerValue {
		return true
	}

	return false
}

// IsValidNoError reports whether the host object is currently in
// a valid state.  This method never returns an error; every
// failure condition is reported as a boolean value of 'false'.
//
// The host object is judged 'valid' when the 'isValid' flag is
// set to 'true'.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, a boolean value of 'false' is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object passes validation;
// otherwise 'false'.
func (nvt *NumericValueType) IsValidNoError() bool {

	if nvt == nil {
		return false
	}

	// TODO - ADD LOCKS!
	/*
		lnst.mu.Lock()

		defer lnst.mu.Unlock()
	*/

	// TODO - CREATE Private helper method :
	// isValidOnErrorNumericValueType()
	// Replace this test with call to
	// isValidOnErrorNumericValueType()
	if int(*nvt) < 1 || int(*nvt) >= len(NumericValueTypeNames) {
		return false
	}

	return true
}

// IsScientificNotation
//
// Returns true if the NumericValueType value is
// ScientificNotationValue.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
//	bool
//
//	Returns true if the value is ScientificNotationValue, otherwise
//	false.
func (nvt *NumericValueType) IsScientificNotation() bool {

	if nvt == nil {
		return false
	}

	if *nvt == ScientificNotationValue {
		return true
	}

	return false
}

// IsValid
//
// Returns true if the NumericValueType value is IntegerValue,
// FloatingPointValue or ScientificNotationValue.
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
//	Returns true if the value is a valid numeric value type, otherwise
//	false.
func (nvt *NumericValueType) IsValid() bool {

	if nvt == nil {
		return false
	}

	switch *nvt {

	case IntegerValue:
		return true

	case FloatingPointValue:
		return true

	case FractionPartValue:
		return true

	case ScientificNotationValue:
		return true

	default:

	}

	return false
}

// NewNumericValueType
//
// Returns a new NumericValueType initialized to InvalidNumericValueType.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumericValueType
//
//	Returns a new NumericValueType initialized to NotValidNumValueType.
func (nvt *NumericValueType) NewNumericValueType() *NumericValueType {

	if nvt == nil {
		return new(NumericValueType)
	}

	var newNumericValueType NumericValueType

	newNumericValueType = InvalidNumericValueType

	return &newNumericValueType
}

// SetFloatingPoint sets the NumericValueType value to
// 'FloatingPointValue'.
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
func (nvt *NumericValueType) SetFloatingPoint() {

	if nvt == nil {
		return
	}

	*nvt = FloatingPointValue

	return
}

// SetFractionPart sets the NumericValueType value to
// 'FractionPartValue'.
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
func (nvt *NumericValueType) SetFractionPart() {

	if nvt == nil {
		return
	}

	*nvt = FractionPartValue

	return
}

// SetInteger sets the NumericValueType value to
// 'IntegerValue'.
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
func (nvt *NumericValueType) SetInteger() {

	if nvt == nil {
		return
	}

	*nvt = IntegerValue

	return
}

// SetInvalid sets the NumericValueType value to
// 'NotValidNumValueType'.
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
func (nvt *NumericValueType) SetInvalid() {

	if nvt == nil {
		return
	}

	*nvt = InvalidNumericValueType

	return
}

// SetScientificNotation sets the NumericValueType value to
// 'ScientificNotationValue'.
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
func (nvt *NumericValueType) SetScientificNotation() {

	if nvt == nil {
		return
	}

	*nvt = ScientificNotationValue

	return
}

// String
//
// Returns the string representation of the NumericValueType value.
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
//	Returns the string representation of the NumericValueType value, or
//	"INVALID" for an out-of-range value.
func (nvt *NumericValueType) String() string {

	if nvt == nil {
		return "INVALID"
	}

	if int(*nvt) < 1 || int(*nvt) >= len(NumericValueTypeNames) {
		return NumericValueTypeNames[0]
	}

	return NumericValueTypeNames[*nvt]
}
