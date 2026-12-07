package floatmech

import "errors"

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
	NotValidNumValueType NumericValueType = iota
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
	"INVALID",
	"IntegerValue",
	"FloatingPointValue",
	"FractionPartValue",
	"ScientificNotation",
}

// Clone
//
// Returns a new NumericValueType pointer holding the same value as
// the receiver.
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
//	Returns a new NumericValueType pointer holding the same value as
//	the receiver.
func (nvt *NumericValueType) Clone() *NumericValueType {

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

// IsNotValid
//
// Returns true if the NumericValueType value is nil or is not one of
// the defined constants.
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
//	Returns true if the value is nil or out of range, otherwise false.
func (nvt *NumericValueType) IsNotValid() bool {

	if nvt == nil {
		return true
	}

	if int(*nvt) < 1 || int(*nvt) >= len(NumericValueTypeNames) {
		return true
	}

	return false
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
// Returns a new NumericValueType initialized to NotValidNumValueType.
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

	newNumericValueType = NotValidNumValueType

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

	*nvt = NotValidNumValueType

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
