package floatmech

import (
	"testing"
)

// TestLeadingNumericSignType_Predicates_00020 exercises
// IsLeadingMinus(), IsLeadingPlus(), IsImpliedPlusSign() and
// IsLeadingTrailingParen() across valid, invalid and nil
// receiver states, verifying the invalid-host and nil-guard
// branches of all four predicate methods.
func TestLeadingNumericSignType_Predicates_00020(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	if !lnst.IsLeadingMinus() {
		t.Errorf("IsLeadingMinus() on default object returned false; want true")
		return
	}

	if lnst.IsLeadingPlus() {
		t.Errorf("IsLeadingPlus() on minus object returned true; want false")
		return
	}

	if lnst.IsImpliedPlusSign() {
		t.Errorf("IsImpliedPlusSign() on minus object returned true; want false")
		return
	}

	if lnst.IsLeadingTrailingParen() {
		t.Errorf("IsLeadingTrailingParen() on minus object returned true; want false")
		return
	}

	lnst.SetLeadingTrailingParenSigns()

	if !lnst.IsLeadingTrailingParen() {
		t.Errorf("IsLeadingTrailingParen() on paren object returned false; want true")
		return
	}

	if lnst.IsLeadingMinus() {
		t.Errorf("IsLeadingMinus() on paren object returned true; want false")
		return
	}

	lnst.SetInvalidLeadingSign()

	if lnst.IsLeadingMinus() {
		t.Errorf("IsLeadingMinus() on invalid object returned true; want false")
		return
	}

	if lnst.IsLeadingPlus() {
		t.Errorf("IsLeadingPlus() on invalid object returned true; want false")
		return
	}

	if lnst.IsImpliedPlusSign() {
		t.Errorf("IsImpliedPlusSign() on invalid object returned true; want false")
		return
	}

	if lnst.IsLeadingTrailingParen() {
		t.Errorf("IsLeadingTrailingParen() on invalid object returned true; want false")
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	if nilLeadingNumericSignType.IsLeadingMinus() {
		t.Errorf("IsLeadingMinus() on nil receiver returned true; want false")
		return
	}

	if nilLeadingNumericSignType.IsLeadingPlus() {
		t.Errorf("IsLeadingPlus() on nil receiver returned true; want false")
		return
	}

	if nilLeadingNumericSignType.IsImpliedPlusSign() {
		t.Errorf("IsImpliedPlusSign() on nil receiver returned true; want false")
		return
	}

	if nilLeadingNumericSignType.IsLeadingTrailingParen() {
		t.Errorf("IsLeadingTrailingParen() on nil receiver returned true; want false")
		return
	}

	return
}

// TestLeadingNumericSignType_CopyErrors_00020 exercises CopyIn()
// and CopyOut() against nil receivers and invalid source
// objects, verifying the error paths of the deep-copy pipeline.
func TestLeadingNumericSignType_CopyErrors_00020(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnst.SetInvalidLeadingSign()

	dest := new(LeadingNumericSignType)

	err := dest.CopyIn(lnst)

	if err == nil {
		t.Errorf("CopyIn() with invalid source returned nil error; want non-nil error")
		return
	}

	err = lnst.CopyOut(dest)

	if err == nil {
		t.Errorf("CopyOut() with invalid host returned nil error; want non-nil error")
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	err = nilLeadingNumericSignType.CopyIn(lnst)

	if err == nil {
		t.Errorf("CopyIn() on nil receiver returned nil error; want non-nil error")
		return
	}

	err = nilLeadingNumericSignType.CopyOut(dest)

	if err == nil {
		t.Errorf("CopyOut() on nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

// TestLeadingNumericSignType_CloneOnErrorInvalidHost_00020
// exercises CloneOnError() against an invalid host object,
// verifying the cloneInto() validation error path.
func TestLeadingNumericSignType_CloneOnErrorInvalidHost_00020(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnst.SetInvalidLeadingSign()

	clone, err := lnst.CloneOnError()

	if err == nil {
		t.Errorf("CloneOnError() on invalid host returned nil error; want non-nil error")
		return
	}

	if clone == nil {
		t.Errorf("CloneOnError() on invalid host returned nil object")
		return
	}

	if clone.IsValidNoError() {
		t.Errorf("CloneOnError() on invalid host produced a valid object; want invalid")
		return
	}

	return
}

// TestLeadingNumericSignType_SetSignStateCycle_00020 exercises
// the state-transition cycle valid -> invalid -> valid on a
// single object, verifying that SetSignState() refreshes the
// 'isValid' flag in both directions across every valid state.
func TestLeadingNumericSignType_SetSignStateCycle_00020(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnst.SetInvalidLeadingSign()

	if lnst.IsValidNoError() {
		t.Errorf("IsValidNoError() after invalidation returned true; want false")
		return
	}

	lnst.SetSignState(ImpliedPlusSign)

	if !lnst.IsValidNoError() {
		t.Errorf("IsValidNoError() after reactivation returned false; want true")
		return
	}

	if !lnst.IsImpliedPlusSign() {
		t.Errorf("IsImpliedPlusSign() after reactivation returned false; want true")
		return
	}

	if lnst.String() != "ImpliedPlus" {
		t.Errorf("String() after reactivation = %s; want ImpliedPlus", lnst.String())
		return
	}

	lnst.SetSignState(LeadingNumericSignState(42))

	if lnst.IsValidNoError() {
		t.Errorf("IsValidNoError() after out-of-range state returned true; want false")
		return
	}

	if lnst.String() != "InvalidLeadingSign" {
		t.Errorf("String() after out-of-range state = %s; want InvalidLeadingSign", lnst.String())
		return
	}

	lnst.SetSignState(InvalidLeadingNumericSignState)

	if lnst.IsValidNoError() {
		t.Errorf("IsValidNoError() after second invalidation returned true; want false")
		return
	}

	if lnst.String() != "InvalidLeadingSign" {
		t.Errorf("String() after second invalidation = %s; want InvalidLeadingSign", lnst.String())
		return
	}

	return
}

// TestLeadingNumericSignType_AreEqualInvalidHost_00020 exercises
// AreEqual() with an invalid host object, verifying that the
// identical-pointer guard and the state comparison behave
// correctly when the host 'isValid' flag is cleared.
func TestLeadingNumericSignType_AreEqualInvalidHost_00020(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnst.SetInvalidLeadingSign()

	isEqual, err := lnst.AreEqual(lnst)

	if err != nil {
		t.Errorf("AreEqual(self) on invalid host returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("AreEqual(self) on invalid host returned false; want true")
		return
	}

	lnstPlus := new(LeadingNumericSignType).NewLeadingNumericSignType()

	lnstPlus.SetLeadingPlusSign()

	isEqual, err = lnst.AreEqual(lnstPlus)

	if err != nil {
		t.Errorf("AreEqual() with invalid host and valid guest returned unexpected error: %v", err)
		return
	}

	if isEqual {
		t.Errorf("AreEqual() with invalid host and valid guest returned true; want false")
		return
	}

	return
}

// TestLeadingNumericSignType_UtilNilTolerance_00020 exercises the
// nil receiver and nil input tolerance guards of the internal
// utility types Util020 through Util070, which are not otherwise
// reachable through the public API.
func TestLeadingNumericSignType_UtilNilTolerance_00020(t *testing.T) {

	var nilUtil020 *leadingNumericSignTypeUtil020

	_, err := nilUtil020.newLeadingNumericSignTypeFromState(LeadingMinusSign)

	if err == nil {
		t.Errorf("Util020 newLeadingNumericSignTypeFromState() on nil receiver returned nil error; want non-nil error")
		return
	}

	isValid, err := nilUtil020.isValidOnErrorLeadingNumericSignType(nil)

	if err == nil {
		t.Errorf("Util020 isValidOnErrorLeadingNumericSignType() on nil receiver returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("Util020 isValidOnErrorLeadingNumericSignType() on nil receiver returned true; want false")
		return
	}

	_, err = nilUtil020.isValidOnErrorLeadingNumericSignType(nil)

	if err == nil {
		t.Errorf("Util020 isValidOnErrorLeadingNumericSignType(nil) on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilUtil030 *leadingNumericSignTypeUtil030

	err = nilUtil030.setDefaultLeadingNumericSignType(nil)

	if err == nil {
		t.Errorf("Util030 setDefaultLeadingNumericSignType() on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilUtil040 *leadingNumericSignTypeUtil040

	err = nilUtil040.setInvalidLeadingNumericSignType(nil)

	if err == nil {
		t.Errorf("Util040 setInvalidLeadingNumericSignType() on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilUtil050 *leadingNumericSignTypeUtil050

	signState := nilUtil050.getSignState(nil)

	if signState != InvalidLeadingNumericSignState {
		t.Errorf("Util050 getSignState() on nil receiver returned %s; want InvalidLeadingSign", signState)
		return
	}

	signState = nilUtil050.getSignState(new(LeadingNumericSignType))

	if signState != InvalidLeadingNumericSignState {
		t.Errorf("Util050 getSignState() on nil receiver returned %s; want InvalidLeadingSign", signState)
		return
	}

	nilUtil050.setSignState(nil, LeadingPlusSign)

	var nilUtil060 *leadingNumericSignTypeUtil060

	err = nilUtil060.cloneInto(nil, nil)

	if err == nil {
		t.Errorf("Util060 cloneInto() on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilLeadingNumericSignType *LeadingNumericSignType

	isValid, err = nilLeadingNumericSignType.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() on nil receiver returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("IsValidOnError() on nil receiver returned true; want false")
		return
	}

	err = new(leadingNumericSignTypeUtil060).cloneInto(nil, nil)

	if err == nil {
		t.Errorf("Util060 cloneInto(nil, nil) returned nil error; want non-nil error")
		return
	}

	err = new(leadingNumericSignTypeUtil060).cloneInto(new(LeadingNumericSignType), nil)

	if err == nil {
		t.Errorf("Util060 cloneInto(valid, nil) returned nil error; want non-nil error")
		return
	}

	var nilUtil070 *leadingNumericSignTypeUtil070

	err = nilUtil070.lockPairLeadingNumericSignTypes(nil, nil)

	if err == nil {
		t.Errorf("Util070 lockPairLeadingNumericSignTypes() on nil receiver returned nil error; want non-nil error")
		return
	}

	err = nilUtil070.unlockPairLeadingNumericSignTypes(nil, nil)

	if err == nil {
		t.Errorf("Util070 unlockPairLeadingNumericSignTypes() on nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

// TestLeadingNumericSignType_NewLeadingNumericSignType_00020
// exercises the zero-value
// NewLeadingNumericSignType() constructor used throughout the
// test suite and verifies its default state.
func TestLeadingNumericSignType_NewLeadingNumericSignType_00020(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	if !lnst.IsValidNoError() {
		t.Errorf("NewLeadingNumericSignType() produced an invalid object; want valid")
		return
	}

	if !lnst.IsLeadingMinus() {
		t.Errorf("NewLeadingNumericSignType() sign state = %s; want LeadingMinus", lnst.String())
		return
	}

	signState, err := lnst.GetSignState()

	if err != nil {
		t.Errorf("GetSignState() returned unexpected error: %v", err)
		return
	}

	if signState != LeadingMinusSign {
		t.Errorf("GetSignState() returned %s; want LeadingMinus", signState)
		return
	}

	return
}
