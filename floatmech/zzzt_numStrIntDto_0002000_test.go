package floatmech

import (
	"testing"
)

// TestNumStrIntDto_Clone_00010 verifies that Clone() on a nil
// receiver returns a non-nil *NumStrIntDto object initialized to an
// invalid state instead of panicking.
func TestNumStrIntDto_Clone_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	cloneDto := nsIntDto.Clone()

	if cloneDto == nil {
		t.Errorf("Clone() on nil receiver returned a nil pointer\n" +
			"expected a newly initialized, non-nil *NumStrIntDto")
		return
	}

	cloneIsValid, err := cloneDto.IsValid()

	if err == nil {
		t.Errorf("IsValid() on clone of nil receiver should have\n"+
			"returned error. It did NOT return the expected error.\n"+
			"cloneIsValid= %v Error= nil", cloneIsValid)
		return
	}

	if cloneIsValid != false {
		t.Errorf("expected clone of nil receiver to be in invalid state\n"+
			"got isValid = %v", cloneIsValid)
		return
	}

	return
}

// TestNumStrIntDto_Clone_00020 verifies that Clone() on a fresh
// (invalid) NumStrIntDto returns a newly initialized invalid object.
func TestNumStrIntDto_Clone_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	cloneDto := nsIntDto.Clone()

	if cloneDto == nil {
		t.Errorf("Clone() returned a nil pointer\n" +
			"expected a non-nil *NumStrIntDto")
		return
	}

	if cloneDto == nsIntDto {
		t.Errorf("Clone() returned the same pointer as the host object\n" +
			"expected a brand-new, independent object")
		return
	}

	cloneIsValid, err := cloneDto.IsValid()

	if err == nil {
		t.Errorf("IsValid() on clone of invalid source NumStrIntDto\n"+
			"should have returned error. It did NOT return the expected error.\n"+
			"cloneIsValid= %v Error= nil", cloneIsValid)
		return
	}

	if cloneIsValid {
		t.Errorf("expected clone of invalid host to be invalid\n"+
			"got isValid = %v", cloneIsValid)
		return
	}

	return
}

// TestNumStrIntDto_Clone_00030 verifies that Clone() of a valid,
// populated positive integer object produces an exact independent
// copy of all member variables.
func TestNumStrIntDto_Clone_00030(t *testing.T) {

	baseStr := "12345"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.Clone()

	if cloneDto == nil {
		t.Errorf("Clone() returned a nil pointer")
		return
	}

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValue()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if cloneAbsValStr != baseStr {
		t.Errorf("Clone abs value mismatch\n"+
			"expected = %s\nactual = %s", baseStr, cloneAbsValStr)
		return
	}

	cloneSignType, err := cloneDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if cloneSignType == nil {
		t.Errorf("GetNumericSignType() on clone returned nil pointer")
		return
	}

	if !cloneSignType.IsPositive() {
		t.Errorf("expected clone sign to be positive\n"+
			"got sign = %v", *cloneSignType)
		return
	}

	cloneSignType.SetNegative()

	hostSignType, err := nsIntDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() on host returned error\n"+
			"Error = %v", err)
		return
	}

	if hostSignType.IsNegative() {
		t.Errorf("mutating clone's NumericSignType pointer affected host\n" +
			"expected host sign to remain positive after clone mutation")
		return
	}

	return
}

// TestNumStrIntDto_Clone_00040 verifies that Clone() of a valid,
// populated negative integer object produces an exact independent
// copy of all member variables, including the leading minus sign flag.
func TestNumStrIntDto_Clone_00040(t *testing.T) {

	baseStr := "-9876"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.Clone()

	if cloneDto == nil {
		t.Errorf("Clone() returned a nil pointer")
		return
	}

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValue()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	expectedAbsValStr := "9876"

	if cloneAbsValStr != expectedAbsValStr {
		t.Errorf("Clone abs value mismatch\n"+
			"expected = %s\nactual = %s", expectedAbsValStr, cloneAbsValStr)
		return
	}

	cloneHasLeadingMinus, err := cloneDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if !cloneHasLeadingMinus {
		t.Errorf("expected clone to have leading minus sign\n"+
			"got hasLeadingMinus = %v", cloneHasLeadingMinus)
		return
	}

	cloneIsNegative, err := cloneDto.GetIsNegativeValue()

	if err != nil {
		t.Errorf("GetIsNegativeValue() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if !cloneIsNegative {
		t.Errorf("expected clone to be negative value\n"+
			"got isNegative = %v", cloneIsNegative)
		return
	}

	return
}

// TestNumStrIntDto_Clone_00050 verifies that Clone() of a valid
// zero-valued integer object produces an independent copy that
// preserves the zero-value flag.
func TestNumStrIntDto_Clone_00050(t *testing.T) {

	baseStr := "0"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.Clone()

	if cloneDto == nil {
		t.Errorf("Clone() returned a nil pointer")
		return
	}

	cloneValueIsZero, err := cloneDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if !cloneValueIsZero {
		t.Errorf("expected clone valueIsZero = true\n"+
			"got valueIsZero = %v", cloneValueIsZero)
		return
	}

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValue()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if cloneAbsValStr != "0" {
		t.Errorf("Clone abs value mismatch\n"+
			"expected = 0\nactual = %s", cloneAbsValStr)
		return
	}

	cloneSignType, err := cloneDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if !cloneSignType.IsPositive() {
		t.Errorf("expected clone sign to be positive (zero treated as positive)\n"+
			"got sign = %v", *cloneSignType)
		return
	}

	return
}

// TestNumStrIntDto_Clone_00060 verifies that Clone() of a valid
// plus-one integer object produces an independent copy that
// preserves the plus-one flag.
func TestNumStrIntDto_Clone_00060(t *testing.T) {

	baseStr := "+1"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.Clone()

	if cloneDto == nil {
		t.Errorf("Clone() returned a nil pointer")
		return
	}

	cloneValueIsPlusOne, err := cloneDto.GetValueIsPlusOne()

	if err != nil {
		t.Errorf("GetValueIsPlusOne() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if !cloneValueIsPlusOne {
		t.Errorf("expected clone valueIsPlusOne = true\n"+
			"got valueIsPlusOne = %v", cloneValueIsPlusOne)
		return
	}

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValue()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if cloneAbsValStr != "1" {
		t.Errorf("Clone abs value mismatch\n"+
			"expected = 1\nactual = %s", cloneAbsValStr)
		return
	}

	cloneHasLeadingPlus, err := cloneDto.GetHasLeadingPlusSign()

	if err != nil {
		t.Errorf("GetHasLeadingPlusSign() on clone returned error\n"+
			"Error = %v", err)
		return
	}

	if !cloneHasLeadingPlus {
		t.Errorf("expected clone to have leading plus sign\n"+
			"got hasLeadingPlus = %v", cloneHasLeadingPlus)
		return
	}

	return
}
