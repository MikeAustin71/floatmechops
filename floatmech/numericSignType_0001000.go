package floatmech

import "errors"

// NumericSignType
//
// Represents the sign of a numeric value as Negative, Zero, or Positive.
type NumericSignType int

// NegativeValue, ZeroValue, PositiveValue
//
// Enumerated constants representing the possible sign states of a numeric value.
const (
	InvalidSign NumericSignType = iota
	NegativeValue
	PositiveValue
)

// NumericSignTypeNames
//
// Maps NumericSignType values to their string representations.
var NumericSignTypeNames = [...]string{
	"Invalid Sign",
	"Negative",
	"Positive",
}

func (nst *NumericSignType) Clone() *NumericSignType {

	var numSignType NumericSignType

	if nst == nil {

		numSignType = InvalidSign

		return &numSignType
	}

	numSignType = *nst

	return &numSignType
}

func (nst *NumericSignType) CopyOut(destinationNumSignType *NumericSignType) error {

	if nst == nil {
		return errors.New("host NumericSignType has nil pointer receiver")
	}

	if destinationNumSignType == nil {
		return errors.New("error: Input parameter destinationNumSignType is nil pointer")
	}

	*destinationNumSignType = *nst

	return nil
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

// IsNegative
//
// Returns true if the NumericSignType value is NegativeValue.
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

	if *nst == NegativeValue {
		return true
	}

	return false
}

// IsPositive
//
// Returns true if the NumericSignType value is PositiveValue.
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

	if *nst == PositiveValue {
		return true
	}

	return false
}

// IsValid
//
// Returns true if the NumericSignType value is NegativeValue, ZeroValue, or PositiveValue.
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
func (nst *NumericSignType) IsValid() bool {

	if nst == nil {
		return false
	}

	switch *nst {

	case NegativeValue:
		return true

	case PositiveValue:
		return true

	default:
		return false
	}

}

func (nst *NumericSignType) IsEqual(guestValue *NumericSignType) bool {

	if nst == nil {
		return false
	}

	if int(*nst) == int(*guestValue) {
		return true
	}

	return false
}

func (nst *NumericSignType) NewNumericSignType() *NumericSignType {

	var numSignType NumericSignType

	numSignType = InvalidSign

	return &numSignType
}

// SetPositive
//
// Sets the NumericSignType value to PositiveValue.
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

	*nst = PositiveValue
}

// SetNegative
//
// Sets the NumericSignType value to NegativeValue.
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

	*nst = NegativeValue
}

func (nst *NumericSignType) SetInvalid() {

	if nst == nil {
		return
	}

	*nst = InvalidSign
}
