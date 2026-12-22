package floatmech

import (
	"testing"
)

// TestLeadingNumericSignType_EnumString_00010 exercises the
// String() method defined on the LeadingNumericSignState
// enumerated type, including the out-of-range fallback behavior
// required by the enumeration architecture.
func TestLeadingNumericSignType_EnumString_00010(t *testing.T) {

	tests := []struct {
		name           string
		signState      LeadingNumericSignState
		expectedString string
	}{
		{
			name:           "invalid_sign_state",
			signState:      InvalidLeadingNumericSignState,
			expectedString: "InvalidLeadingSign",
		},
		{
			name:           "leading_minus_sign_state",
			signState:      LeadingMinusSign,
			expectedString: "LeadingMinus",
		},
		{
			name:           "leading_plus_sign_state",
			signState:      LeadingPlusSign,
			expectedString: "LeadingPlus",
		},
		{
			name:           "implied_plus_sign_state",
			signState:      ImpliedPlusSign,
			expectedString: "ImpliedPlus",
		},
		{
			name:           "leading_trailing_paren_sign_state",
			signState:      LeadingTrailingParenSigns,
			expectedString: "LeadingTrailingParen",
		},
		{
			name:           "out_of_range_high",
			signState:      LeadingNumericSignState(99),
			expectedString: "InvalidLeadingSign",
		},
		{
			name:           "out_of_range_negative",
			signState:      LeadingNumericSignState(-1),
			expectedString: "InvalidLeadingSign",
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

// TestLeadingNumericSignType_AreEqual_00010 exercises AreEqual()
// against nil, distinct and identical (self) instances.  The
// self-instance scenario verifies the identical-pointer guard
// which prevents a self-deadlock on the non-reentrant mutex.
func TestLeadingNumericSignType_AreEqual_00010(t *testing.T) {

	lnstMinus := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnstPlus, err := lnstMinus.CloneNoError().CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned unexpected error: %v", err)
		return
	}

	lnstPlus.SetLeadingPlusSign()

	isEqual, err := lnstMinus.AreEqual(lnstMinus)

	if err != nil {
		t.Errorf("AreEqual(self) returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("AreEqual(self) returned false; want true")
		return
	}

	isEqual, err = lnstMinus.AreEqual(lnstPlus)

	if err != nil {
		t.Errorf("AreEqual(distinct) returned unexpected error: %v", err)
		return
	}

	if isEqual {
		t.Errorf("AreEqual(distinct) returned true; want false")
		return
	}

	isEqual, err = lnstPlus.AreEqual(lnstMinus)

	if err != nil {
		t.Errorf("AreEqual(reversed distinct) returned unexpected error: %v", err)
		return
	}

	if isEqual {
		t.Errorf("AreEqual(reversed distinct) returned true; want false")
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	isEqual, err = nilLeadingNumericSignType.AreEqual(lnstMinus)

	if err == nil {
		t.Errorf("AreEqual() on nil receiver returned nil error; want non-nil error")
		return
	}

	if isEqual {
		t.Errorf("AreEqual() on nil receiver returned true; want false")
		return
	}

	isEqual, err = lnstMinus.AreEqual(nil)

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

// TestLeadingNumericSignType_SelfCopy_00010 verifies that
// CopyIn() and CopyOut() invoked with identical host and peer
// pointers perform a no-op copy instead of self-deadlocking on
// the non-reentrant mutex.
func TestLeadingNumericSignType_SelfCopy_00010(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnst.SetLeadingPlusSign()

	err := lnst.CopyIn(lnst)

	if err != nil {
		t.Errorf("CopyIn(self) returned unexpected error: %v", err)
		return
	}

	if !lnst.IsLeadingPlus() {
		t.Errorf("CopyIn(self) altered the host sign state; want LeadingPlus")
		return
	}

	err = lnst.CopyOut(lnst)

	if err != nil {
		t.Errorf("CopyOut(self) returned unexpected error: %v", err)
		return
	}

	if !lnst.IsLeadingPlus() {
		t.Errorf("CopyOut(self) altered the host sign state; want LeadingPlus")
		return
	}

	return
}

// TestLeadingNumericSignType_StateAccessors_00010 exercises
// GetSignState() and SetSignState() on valid, invalid and nil
// receivers.
func TestLeadingNumericSignType_StateAccessors_00010(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	signState, err := lnst.GetSignState()

	if err != nil {
		t.Errorf("GetSignState() returned unexpected error: %v", err)
		return
	}

	if signState != LeadingMinusSign {
		t.Errorf("GetSignState() returned %s; want LeadingMinus", signState)
		return
	}

	lnst.SetSignState(LeadingTrailingParenSigns)

	signState, err = lnst.GetSignState()

	if err != nil {
		t.Errorf("GetSignState() after SetSignState() returned unexpected error: %v", err)
		return
	}

	if signState != LeadingTrailingParenSigns {
		t.Errorf("GetSignState() after SetSignState() returned %s; want LeadingTrailingParen", signState)
		return
	}

	lnst.SetSignState(InvalidLeadingNumericSignState)

	signState, err = lnst.GetSignState()

	if err == nil {
		t.Errorf("GetSignState() on invalid host returned nil error; want non-nil error")
		return
	}

	if signState != InvalidLeadingNumericSignState {
		t.Errorf("GetSignState() on invalid host returned %s; want InvalidLeadingSign", signState)
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	signState, err = nilLeadingNumericSignType.GetSignState()

	if err == nil {
		t.Errorf("GetSignState() on nil receiver returned nil error; want non-nil error")
		return
	}

	if signState != InvalidLeadingNumericSignState {
		t.Errorf("GetSignState() on nil receiver returned %s; want InvalidLeadingSign", signState)
		return
	}

	nilLeadingNumericSignType.SetSignState(ImpliedPlusSign)

	return
}

// TestLeadingNumericSignType_NewLeadingNumericSignTypeFromState_00010
// exercises the enumerated state factory method against valid,
// invalid and out-of-range state constants, plus a nil receiver.
func TestLeadingNumericSignType_NewLeadingNumericSignTypeFromState_00010(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	newObj, err := lnst.NewLeadingNumericSignTypeFromState(ImpliedPlusSign)

	if err != nil {
		t.Errorf("NewLeadingNumericSignTypeFromState(ImpliedPlusSign) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewLeadingNumericSignTypeFromState(ImpliedPlusSign) returned nil object")
		return
	}

	if !newObj.IsImpliedPlusSign() {
		t.Errorf("NewLeadingNumericSignTypeFromState(ImpliedPlusSign) produced a non-implied-plus object")
		return
	}

	if !newObj.IsValidNoError() {
		t.Errorf("NewLeadingNumericSignTypeFromState(ImpliedPlusSign) produced an invalid object")
		return
	}

	newObj, err = lnst.NewLeadingNumericSignTypeFromState(InvalidLeadingNumericSignState)

	if err != nil {
		t.Errorf("NewLeadingNumericSignTypeFromState(Invalid) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewLeadingNumericSignTypeFromState(Invalid) returned nil object")
		return
	}

	if newObj.IsValidNoError() {
		t.Errorf("NewLeadingNumericSignTypeFromState(Invalid) produced a valid object; want invalid")
		return
	}

	newObj, err = lnst.NewLeadingNumericSignTypeFromState(LeadingNumericSignState(42))

	if err != nil {
		t.Errorf("NewLeadingNumericSignTypeFromState(out-of-range) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewLeadingNumericSignTypeFromState(out-of-range) returned nil object")
		return
	}

	if newObj.String() != "InvalidLeadingSign" {
		t.Errorf("NewLeadingNumericSignTypeFromState(out-of-range) string = %s; want InvalidLeadingSign", newObj.String())
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	newObj, err = nilLeadingNumericSignType.NewLeadingNumericSignTypeFromState(LeadingPlusSign)

	if err == nil {
		t.Errorf("NewLeadingNumericSignTypeFromState() on nil receiver returned nil error; want non-nil error")
		return
	}

	if newObj != nil {
		t.Errorf("NewLeadingNumericSignTypeFromState() on nil receiver returned non-nil object; want nil")
		return
	}

	return
}

// TestLeadingNumericSignType_ValidityAndString_00010 exercises
// IsValidNoError(), IsValidOnError() and String() across valid,
// invalid and nil receiver states.
func TestLeadingNumericSignType_ValidityAndString_00010(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	if !lnst.IsValidNoError() {
		t.Errorf("IsValidNoError() on valid object returned false; want true")
		return
	}

	isValid, err := lnst.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() on valid object returned unexpected error: %v", err)
		return
	}

	if !isValid {
		t.Errorf("IsValidOnError() on valid object returned false; want true")
		return
	}

	if lnst.String() != "LeadingMinus" {
		t.Errorf("String() on minus object = %s; want LeadingMinus", lnst.String())
		return
	}

	lnst.SetInvalidLeadingSign()

	if lnst.IsValidNoError() {
		t.Errorf("IsValidNoError() on invalid object returned true; want false")
		return
	}

	isValid, err = lnst.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() on invalid object returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("IsValidOnError() on invalid object returned true; want false")
		return
	}

	if lnst.String() != "InvalidLeadingSign" {
		t.Errorf("String() on invalid object = %s; want InvalidLeadingSign", lnst.String())
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	if nilLeadingNumericSignType.IsValidNoError() {
		t.Errorf("IsValidNoError() on nil receiver returned true; want false")
		return
	}

	if nilLeadingNumericSignType.String() != "InvalidLeadingSign" {
		t.Errorf("String() on nil receiver = %s; want InvalidLeadingSign", nilLeadingNumericSignType.String())
		return
	}

	return
}

// TestLeadingNumericSignType_CloneAndCopy_00010 exercises
// CloneNoError(), CloneOnError(), CopyIn() and CopyOut(),
// including nil input parameter handling.
func TestLeadingNumericSignType_CloneAndCopy_00010(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnst.SetLeadingTrailingParenSigns()

	clone, err := lnst.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned unexpected error: %v", err)
		return
	}

	if clone == nil {
		t.Errorf("CloneOnError() returned nil object")
		return
	}

	isEqual, err := clone.AreEqual(lnst)

	if err != nil {
		t.Errorf("AreEqual() returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("clone sign state does not equal host sign state")
		return
	}

	clone.SetLeadingMinusSign()

	if clone.IsLeadingMinus() != true {
		t.Errorf("clone mutation did not take effect; want LeadingMinus")
		return
	}

	if lnst.IsLeadingTrailingParen() != true {
		t.Errorf("mutating the clone affected the host; want host to remain LeadingTrailingParen")
		return
	}

	noErrorClone := lnst.CloneNoError()

	if noErrorClone == nil {
		t.Errorf("CloneNoError() returned nil object")
		return
	}

	if noErrorClone.IsLeadingTrailingParen() != true {
		t.Errorf("CloneNoError() clone sign state = %s; want LeadingTrailingParen", noErrorClone.String())
		return
	}

	dest := new(LeadingNumericSignType)

	err = lnst.CopyOut(dest)

	if err != nil {
		t.Errorf("CopyOut() returned unexpected error: %v", err)
		return
	}

	if dest.IsLeadingTrailingParen() != true {
		t.Errorf("CopyOut() destination sign state = %s; want LeadingTrailingParen", dest.String())
		return
	}

	err = dest.CopyIn(lnst)

	if err != nil {
		t.Errorf("CopyIn() returned unexpected error: %v", err)
		return
	}

	if lnst.IsLeadingTrailingParen() != true {
		t.Errorf("CopyIn() failed to update host sign state")
		return
	}

	err = lnst.CopyIn(nil)

	if err == nil {
		t.Errorf("CopyIn(nil) returned nil error; want non-nil error")
		return
	}

	err = lnst.CopyOut(nil)

	if err == nil {
		t.Errorf("CopyOut(nil) returned nil error; want non-nil error")
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	noErrorCloneFromNil := nilLeadingNumericSignType.CloneNoError()

	if noErrorCloneFromNil == nil {
		t.Errorf("CloneNoError() on nil receiver returned nil object")
		return
	}

	if noErrorCloneFromNil.IsValidNoError() {
		t.Errorf("CloneNoError() on nil receiver produced a valid object; want invalid")
		return
	}

	cloneFromNil, err := nilLeadingNumericSignType.CloneOnError()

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
