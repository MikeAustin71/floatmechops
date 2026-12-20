package floatmech

import (
	"testing"
)

// TestNumericSignType_IsNegativeIsPositive_00020 exercises
// IsNegative() and IsPositive() across valid, invalid and nil
// receiver states, verifying the invalid-host and nil-guard
// branches of both predicate methods.
func TestNumericSignType_IsNegativeIsPositive_00020(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	if !nstPos.IsPositive() {
		t.Errorf("IsPositive() on positive object returned false; want true")
		return
	}

	if nstPos.IsNegative() {
		t.Errorf("IsNegative() on positive object returned true; want false")
		return
	}

	nstPos.SetNegativeSign()

	if !nstPos.IsNegative() {
		t.Errorf("IsNegative() on negative object returned false; want true")
		return
	}

	if nstPos.IsPositive() {
		t.Errorf("IsPositive() on negative object returned true; want false")
		return
	}

	nstPos.SetInvalidNumericSign()

	if nstPos.IsNegative() {
		t.Errorf("IsNegative() on invalid object returned true; want false")
		return
	}

	if nstPos.IsPositive() {
		t.Errorf("IsPositive() on invalid object returned true; want false")
		return
	}

	var nilNumericSignType *NumericSignType

	if nilNumericSignType.IsNegative() {
		t.Errorf("IsNegative() on nil receiver returned true; want false")
		return
	}

	if nilNumericSignType.IsPositive() {
		t.Errorf("IsPositive() on nil receiver returned true; want false")
		return
	}

	return
}

// TestNumericSignType_CopyErrors_00020 exercises CopyIn() and
// CopyOut() against nil receivers and invalid source objects,
// verifying the error paths of the deep-copy pipeline.
func TestNumericSignType_CopyErrors_00020(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	nstPos.SetInvalidNumericSign()

	dest := new(NumericSignType)

	err := dest.CopyIn(nstPos)

	if err == nil {
		t.Errorf("CopyIn() with invalid source returned nil error; want non-nil error")
		return
	}

	err = nstPos.CopyOut(dest)

	if err == nil {
		t.Errorf("CopyOut() with invalid host returned nil error; want non-nil error")
		return
	}

	var nilNumericSignType *NumericSignType

	err = nilNumericSignType.CopyIn(nstPos)

	if err == nil {
		t.Errorf("CopyIn() on nil receiver returned nil error; want non-nil error")
		return
	}

	err = nilNumericSignType.CopyOut(dest)

	if err == nil {
		t.Errorf("CopyOut() on nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

// TestNumericSignType_CloneOnErrorInvalidHost_00020 exercises
// CloneOnError() against an invalid host object, verifying the
// cloneInto() validation error path.
func TestNumericSignType_CloneOnErrorInvalidHost_00020(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	nstPos.SetInvalidNumericSign()

	clone, err := nstPos.CloneOnError()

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

// TestNumericSignType_SetSignStateCycle_00020 exercises the
// state-transition cycle valid -> invalid -> valid on a single
// object, verifying that SetSignState() refreshes the 'isValid'
// flag in both directions.
func TestNumericSignType_SetSignStateCycle_00020(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	nstPos.SetInvalidNumericSign()

	if nstPos.IsValidNoError() {
		t.Errorf("IsValidNoError() after invalidation returned true; want false")
		return
	}

	nstPos.SetSignState(PositiveSign)

	if !nstPos.IsValidNoError() {
		t.Errorf("IsValidNoError() after reactivation returned false; want true")
		return
	}

	if !nstPos.IsPositive() {
		t.Errorf("IsPositive() after reactivation returned false; want true")
		return
	}

	if nstPos.String() != "Positive" {
		t.Errorf("String() after reactivation = %s; want Positive", nstPos.String())
		return
	}

	nstPos.SetSignState(InvalidNumericSignState)

	if nstPos.IsValidNoError() {
		t.Errorf("IsValidNoError() after second invalidation returned true; want false")
		return
	}

	if nstPos.String() != "InvalidNumericSign" {
		t.Errorf("String() after second invalidation = %s; want InvalidNumericSign", nstPos.String())
		return
	}

	return
}

// TestNumericSignType_AreEqualInvalidHost_00020 exercises
// AreEqual() with an invalid host object, verifying that the
// identical-pointer guard and the state comparison behave
// correctly when the host 'isValid' flag is cleared.
func TestNumericSignType_AreEqualInvalidHost_00020(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	nstPos.SetInvalidNumericSign()

	isEqual, err := nstPos.AreEqual(nstPos)

	if err != nil {
		t.Errorf("AreEqual(self) on invalid host returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("AreEqual(self) on invalid host returned false; want true")
		return
	}

	nstNeg := new(NumericSignType).NewNumericSignType()

	nstNeg.SetNegativeSign()

	isEqual, err = nstPos.AreEqual(nstNeg)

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

// TestNumericSignType_UtilNilTolerance_00020 exercises the nil
// receiver and nil input tolerance guards of the internal
// utility types Util020 through Util060, which are not
// otherwise reachable through the public API.
func TestNumericSignType_UtilNilTolerance_00020(t *testing.T) {

	var nilUtil020 *numericSignTypeUtil020

	_, err := nilUtil020.newNumericSignTypeFromState(PositiveSign)

	if err == nil {
		t.Errorf("Util020 newNumericSignTypeFromState() on nil receiver returned nil error; want non-nil error")
		return
	}

	isValid, err := nilUtil020.isValidOnErrorNumericSignType(nil)

	if err == nil {
		t.Errorf("Util020 isValidOnErrorNumericSignType() on nil receiver returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("Util020 isValidOnErrorNumericSignType() on nil receiver returned true; want false")
		return
	}

	_, err = nilUtil020.isValidOnErrorNumericSignType(nil)

	if err == nil {
		t.Errorf("Util020 isValidOnErrorNumericSignType(nil) on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilUtil030 *numericSignTypeUtil030

	err = nilUtil030.setDefaultNumericSignType(nil)

	if err == nil {
		t.Errorf("Util030 setDefaultNumericSignType() on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilUtil040 *numericSignTypeUtil040

	err = nilUtil040.setInvalidNumericSignType(nil)

	if err == nil {
		t.Errorf("Util040 setInvalidNumericSignType() on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilUtil050 *numericSignTypeUtil050

	signState := nilUtil050.getSignState(nil)

	if signState != InvalidNumericSignState {
		t.Errorf("Util050 getSignState() on nil receiver returned %s; want InvalidNumericSign", signState)
		return
	}

	signState = nilUtil050.getSignState(new(NumericSignType))

	if signState != InvalidNumericSignState {
		t.Errorf("Util050 getSignState() on nil receiver returned %s; want InvalidNumericSign", signState)
		return
	}

	nilUtil050.setSignState(nil, PositiveSign)

	var nilUtil060 *numericSignTypeUtil060

	err = nilUtil060.cloneInto(nil, nil)

	if err == nil {
		t.Errorf("Util060 cloneInto() on nil receiver returned nil error; want non-nil error")
		return
	}

	var nilNumericSignType *NumericSignType

	isValid, err = nilNumericSignType.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() on nil receiver returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("IsValidOnError() on nil receiver returned true; want false")
		return
	}

	err = new(numericSignTypeUtil060).cloneInto(nil, nil)

	if err == nil {
		t.Errorf("Util060 cloneInto(nil, nil) returned nil error; want non-nil error")
		return
	}

	err = new(numericSignTypeUtil060).cloneInto(new(NumericSignType), nil)

	if err == nil {
		t.Errorf("Util060 cloneInto(valid, nil) returned nil error; want non-nil error")
		return
	}

	return
}

// TestNumericSignType_NewNumericSignType_00020 exercises the
// zero-value NewNumericSignType() constructor used throughout
// the test suite and verifies its default state.
func TestNumericSignType_NewNumericSignType_00020(t *testing.T) {

	nstPos := new(NumericSignType).NewNumericSignType()

	if !nstPos.IsValidNoError() {
		t.Errorf("NewNumericSignType() produced an invalid object; want valid")
		return
	}

	if !nstPos.IsPositive() {
		t.Errorf("NewNumericSignType() sign state = %s; want Positive", nstPos.String())
		return
	}

	signState, err := nstPos.GetSignState()

	if err != nil {
		t.Errorf("GetSignState() returned unexpected error: %v", err)
		return
	}

	if signState != PositiveSign {
		t.Errorf("GetSignState() returned %s; want Positive", signState)
		return
	}

	return
}
