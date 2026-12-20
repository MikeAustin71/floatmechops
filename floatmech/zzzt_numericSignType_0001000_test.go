package floatmech

import (
	"testing"
)

// TestNumericSignType_EnumString exercises the String() method
// defined on the NumericSignState enumerated type, including the
// out-of-range fallback behavior required by the enumeration
// architecture.
func TestNumericSignType_EnumString_00010(t *testing.T) {

	tests := []struct {
		name           string
		signState      NumericSignState
		expectedString string
	}{
		{
			name:           "invalid_sign_state",
			signState:      InvalidNumericSignState,
			expectedString: "InvalidNumericSign",
		},
		{
			name:           "negative_sign_state",
			signState:      NegativeSign,
			expectedString: "Negative",
		},
		{
			name:           "positive_sign_state",
			signState:      PositiveSign,
			expectedString: "Positive",
		},
		{
			name:           "out_of_range_high",
			signState:      NumericSignState(99),
			expectedString: "InvalidNumericSign",
		},
		{
			name:           "out_of_range_negative",
			signState:      NumericSignState(-1),
			expectedString: "InvalidNumericSign",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			actualString := tt.signState.String()

			if actualString != tt.expectedString {
				t.Errorf("%s: expected string %q, got %q",
					tt.name, tt.expectedString, actualString)
				return
			}
		})
	}

	return
}

// TestNumericSignType_AreEqual_00010 exercises AreEqual() against
// nil, distinct and identical (self) instances.  The self-instance
// scenario verifies the identical-pointer guard which prevents a
// self-deadlock on the non-reentrant mutex.
func TestNumericSignType_AreEqual_00010(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	nstNeg, err := nstPos.CloneNoError().CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned unexpected error: %v", err)
		return
	}

	nstNeg.SetNegativeSign()

	isEqual, err := nstPos.AreEqual(nstPos)

	if err != nil {
		t.Errorf("AreEqual(self) returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("AreEqual(self) returned false; want true")
		return
	}

	isEqual, err = nstPos.AreEqual(nstNeg)

	if err != nil {
		t.Errorf("AreEqual(distinct) returned unexpected error: %v", err)
		return
	}

	if isEqual {
		t.Errorf("AreEqual(distinct) returned true; want false")
		return
	}

	var nilNumericSignType *NumericSignType

	isEqual, err = nilNumericSignType.AreEqual(nstPos)

	if err == nil {
		t.Errorf("AreEqual() on nil receiver returned nil error; want non-nil error")
		return
	}

	if isEqual {
		t.Errorf("AreEqual() on nil receiver returned true; want false")
		return
	}

	isEqual, err = nstPos.AreEqual(nil)

	if err == nil {
		t.Errorf("AreEqual(nil guest) returned nil error; want non-nil error")
		return
	}

	if isEqual {
		t.Errorf("AreEqual(nil guest) returned true; want false")
		return
	}

	return
}

// TestNumericSignType_SelfCopy_00010 verifies that CopyIn() and
// CopyOut() invoked with identical host and peer pointers perform
// a no-op copy instead of self-deadlocking on the non-reentrant
// mutex.
func TestNumericSignType_SelfCopy_00010(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	nstPos.SetNegativeSign()

	err := nstPos.CopyIn(nstPos)

	if err != nil {
		t.Errorf("CopyIn(self) returned unexpected error: %v", err)
		return
	}

	if !nstPos.IsNegative() {
		t.Errorf("CopyIn(self) altered the host sign state; want Negative")
		return
	}

	err = nstPos.CopyOut(nstPos)

	if err != nil {
		t.Errorf("CopyOut(self) returned unexpected error: %v", err)
		return
	}

	if !nstPos.IsNegative() {
		t.Errorf("CopyOut(self) altered the host sign state; want Negative")
		return
	}

	return
}

// TestNumericSignType_StateAccessors_00010 exercises GetSignState()
// and SetSignState() on valid, invalid and nil receivers.
func TestNumericSignType_StateAccessors_00010(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	signState, err := nstPos.GetSignState()

	if err != nil {
		t.Errorf("GetSignState() returned unexpected error: %v", err)
		return
	}

	if signState != PositiveSign {
		t.Errorf("GetSignState() returned %s; want Positive", signState)
		return
	}

	nstPos.SetSignState(NegativeSign)

	signState, err = nstPos.GetSignState()

	if err != nil {
		t.Errorf("GetSignState() after SetSignState() returned unexpected error: %v", err)
		return
	}

	if signState != NegativeSign {
		t.Errorf("GetSignState() after SetSignState() returned %s; want Negative", signState)
		return
	}

	nstPos.SetSignState(InvalidNumericSignState)

	signState, err = nstPos.GetSignState()

	if err == nil {
		t.Errorf("GetSignState() on invalid host returned nil error; want non-nil error")
		return
	}

	if signState != InvalidNumericSignState {
		t.Errorf("GetSignState() on invalid host returned %s; want InvalidNumericSign", signState)
		return
	}

	var nilNumericSignType *NumericSignType

	signState, err = nilNumericSignType.GetSignState()

	if err == nil {
		t.Errorf("GetSignState() on nil receiver returned nil error; want non-nil error")
		return
	}

	if signState != InvalidNumericSignState {
		t.Errorf("GetSignState() on nil receiver returned %s; want InvalidNumericSign", signState)
		return
	}

	nilNumericSignType.SetSignState(NegativeSign)

	return
}

// TestNumericSignType_NewNumericSignTypeFromState_00010 exercises
// the enumerated state factory method against valid, invalid and
// out-of-range state constants, plus a nil receiver.
func TestNumericSignType_NewNumericSignTypeFromState_00010(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	newObj, err := nstPos.NewNumericSignTypeFromState(NegativeSign)

	if err != nil {
		t.Errorf("NewNumericSignTypeFromState(NegativeSign) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewNumericSignTypeFromState(NegativeSign) returned nil object")
		return
	}

	if !newObj.IsNegative() {
		t.Errorf("NewNumericSignTypeFromState(NegativeSign) produced a non-negative object")
		return
	}

	if !newObj.IsValidNoError() {
		t.Errorf("NewNumericSignTypeFromState(NegativeSign) produced an invalid object")
		return
	}

	newObj, err = nstPos.NewNumericSignTypeFromState(InvalidNumericSignState)

	if err != nil {
		t.Errorf("NewNumericSignTypeFromState(Invalid) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewNumericSignTypeFromState(Invalid) returned nil object")
		return
	}

	if newObj.IsValidNoError() {
		t.Errorf("NewNumericSignTypeFromState(Invalid) produced a valid object; want invalid")
		return
	}

	newObj, err = nstPos.NewNumericSignTypeFromState(NumericSignState(42))

	if err != nil {
		t.Errorf("NewNumericSignTypeFromState(out-of-range) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewNumericSignTypeFromState(out-of-range) returned nil object")
		return
	}

	if newObj.String() != "InvalidNumericSign" {
		t.Errorf("NewNumericSignTypeFromState(out-of-range) string = %s; want InvalidNumericSign", newObj.String())
		return
	}

	var nilNumericSignType *NumericSignType

	newObj, err = nilNumericSignType.NewNumericSignTypeFromState(PositiveSign)

	if err == nil {
		t.Errorf("NewNumericSignTypeFromState() on nil receiver returned nil error; want non-nil error")
		return
	}

	if newObj != nil {
		t.Errorf("NewNumericSignTypeFromState() on nil receiver returned non-nil object; want nil")
		return
	}

	return
}

// TestNumericSignType_ValidityAndString_00010 exercises
// IsValidNoError(), IsValidOnError() and String() across valid,
// invalid and nil receiver states.
func TestNumericSignType_ValidityAndString_00010(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	if !nstPos.IsValidNoError() {
		t.Errorf("IsValidNoError() on valid object returned false; want true")
		return
	}

	isValid, err := nstPos.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() on valid object returned unexpected error: %v", err)
		return
	}

	if !isValid {
		t.Errorf("IsValidOnError() on valid object returned false; want true")
		return
	}

	if nstPos.String() != "Positive" {
		t.Errorf("String() on positive object = %s; want Positive", nstPos.String())
		return
	}

	nstPos.SetInvalidNumericSign()

	if nstPos.IsValidNoError() {
		t.Errorf("IsValidNoError() on invalid object returned true; want false")
		return
	}

	isValid, err = nstPos.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() on invalid object returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("IsValidOnError() on invalid object returned true; want false")
		return
	}

	if nstPos.String() != "InvalidNumericSign" {
		t.Errorf("String() on invalid object = %s; want InvalidNumericSign", nstPos.String())
		return
	}

	var nilNumericSignType *NumericSignType

	if nilNumericSignType.IsValidNoError() {
		t.Errorf("IsValidNoError() on nil receiver returned true; want false")
		return
	}

	if nilNumericSignType.String() != "InvalidNumericSign" {
		t.Errorf("String() on nil receiver = %s; want InvalidNumericSign", nilNumericSignType.String())
		return
	}

	return
}

// TestNumericSignType_CloneAndCopy_00010 exercises CloneNoError(),
// CloneOnError(), CopyIn() and CopyOut(), including nil input
// parameter handling.
func TestNumericSignType_CloneAndCopy_00010(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	nstPos.SetNegativeSign()

	clone, err := nstPos.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned unexpected error: %v", err)
		return
	}

	if clone == nil {
		t.Errorf("CloneOnError() returned nil object")
		return
	}

	isEqual, err := clone.AreEqual(nstPos)

	if err != nil {
		t.Errorf("AreEqual() returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("clone sign state does not equal host sign state")
		return
	}

	clone.SetPositiveSign()

	if clone.IsPositive() != true {
		t.Errorf("clone mutation did not take effect; want Positive")
		return
	}

	if nstPos.IsNegative() != true {
		t.Errorf("mutating the clone affected the host; want host to remain Negative")
		return
	}

	noErrorClone := nstPos.CloneNoError()

	if noErrorClone == nil {
		t.Errorf("CloneNoError() returned nil object")
		return
	}

	if noErrorClone.IsNegative() != true {
		t.Errorf("CloneNoError() clone sign state = %s; want Negative", noErrorClone.String())
		return
	}

	dest := new(NumericSignType)

	err = nstPos.CopyOut(dest)

	if err != nil {
		t.Errorf("CopyOut() returned unexpected error: %v", err)
		return
	}

	if dest.IsNegative() != true {
		t.Errorf("CopyOut() destination sign state = %s; want Negative", dest.String())
		return
	}

	err = dest.CopyIn(nstPos)

	if err != nil {
		t.Errorf("CopyIn() returned unexpected error: %v", err)
		return
	}

	if nstPos.IsNegative() != true {
		t.Errorf("CopyIn() failed to update host sign state")
		return
	}

	err = nstPos.CopyIn(nil)

	if err == nil {
		t.Errorf("CopyIn(nil) returned nil error; want non-nil error")
		return
	}

	err = nstPos.CopyOut(nil)

	if err == nil {
		t.Errorf("CopyOut(nil) returned nil error; want non-nil error")
		return
	}

	var nilNumericSignType *NumericSignType

	noErrorCloneFromNil := nilNumericSignType.CloneNoError()

	if noErrorCloneFromNil == nil {
		t.Errorf("CloneNoError() on nil receiver returned nil object")
		return
	}

	if noErrorCloneFromNil.IsValidNoError() {
		t.Errorf("CloneNoError() on nil receiver produced a valid object; want invalid")
		return
	}

	cloneFromNil, err := nilNumericSignType.CloneOnError()

	if err == nil {
		t.Errorf("CloneOnError() on nil receiver returned nil error; want non-nil error")
		return
	}

	if cloneFromNil == nil {
		t.Errorf("CloneOnError() on nil receiver returned nil object")
		return
	}

	return
}
