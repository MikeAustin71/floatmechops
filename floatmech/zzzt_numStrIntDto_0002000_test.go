package floatmech

import (
	"testing"
)

// TestNumStrIntDto_CloneNoError_00010 verifies that Clone() on a nil
// receiver returns a non-nil *NumStrIntDto object initialized to an
// invalid state instead of panicking.
func TestNumStrIntDto_CloneNoError_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	cloneDto := nsIntDto.CloneNoError()

	if cloneDto.isValid == true {
		t.Errorf("Clone() on nil receiver returned an invalid 'cloneDto'.\n" +
			"This 'cloneDto' is labeled 'valid'")
		return
	}

	cloneIsValid, err := cloneDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() on clone of nil receiver should have\n"+
			"returned error. It did NOT return the expected error.\n"+
			"cloneIsValid= %v Error= nil", cloneIsValid)
		return
	}

	if cloneIsValid == true {
		t.Errorf("expected clone of nil receiver to be in an INVALID state\n"+
			"got isValid = %v", cloneIsValid)
		return
	}

	return
}

// TestNumStrIntDto_CloneNoError_00020 verifies that Clone() on a fresh
// (empty) NumStrIntDto returns a newly initialized invalid object.
func TestNumStrIntDto_CloneNoError_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	cloneDto := nsIntDto.CloneNoError()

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

	cloneIsValid, err := cloneDto.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() on clone of valid empty source NumStrIntDto\n"+
			"SHOULD NOT have returned error. It did return an unexpected error.\n"+
			"cloneIsValid= %v Error= nil", cloneIsValid)
		return
	}

	if !cloneIsValid {
		t.Errorf("expected clone of empty NumStrIntDto to be VALID.\n"+
			"got isValid = %v", cloneIsValid)
		return
	}

	return
}

// TestNumStrIntDto_CloneNoError_00030 verifies that Clone() of a valid,
// populated positive integer object produces an exact independent
// copy of all member variables.
func TestNumStrIntDto_CloneNoError_00030(t *testing.T) {

	baseStr := "12345"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.CloneNoError()

	if cloneDto == nil {
		t.Errorf("Clone() returned a nil pointer")
		return
	}

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValueStr()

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
			"got sign = %s", cloneSignType.String())
		return
	}

	cloneSignType.SetNegativeSign()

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

// TestNumStrIntDto_CloneNoError_00040 verifies that Clone() of a valid,
// populated negative integer object produces an exact independent
// copy of all member variables, including the leading minus sign flag.
func TestNumStrIntDto_CloneNoError_00040(t *testing.T) {

	baseStr := "-9876"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.CloneNoError()

	if cloneDto == nil {
		t.Errorf("Clone() returned a nil pointer")
		return
	}

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValueStr()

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

// TestNumStrIntDto_CloneNoError_00050 verifies that Clone() of a valid
// zero-valued integer object produces an independent copy that
// preserves the zero-value flag.
func TestNumStrIntDto_CloneNoError_00050(t *testing.T) {

	baseStr := "0"

	thousandsSeparatorStr := ","

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.CloneNoError()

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

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValueStr()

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
			"got sign = %s", cloneSignType.String())
		return
	}

	return
}

// TestNumStrIntDto_CloneNoError_00060 verifies that Clone() of a valid
// plus-one integer object produces an independent copy that
// preserves the plus-one flag.
func TestNumStrIntDto_CloneNoError_00060(t *testing.T) {

	baseStr := "+1"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	cloneDto := nsIntDto.CloneNoError()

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

	cloneAbsValStr, err := cloneDto.GetIntNumStrAbsValueStr()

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

func TestNumStrIntDto_CloneOnError_00010(t *testing.T) {

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	origNumericDigits := "12345"

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits(origNumericDigits, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	isValid, err := sourceDto.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() returned error\nError = %v", err)
		return
	}

	if !isValid {
		t.Errorf("IsValidOnError() returned invalid value\n"+
			"isValid = %v", isValid)
		return
	}

	destination, err := sourceDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned error\nError = %v", err)
		return
	}

	isValid, err = destination.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() returned error on destination.IsValidOnError()\nError = %v", err)
		return
	}

	destNumStr, err := destination.GetIntNumStrAbsValueStr()

	if destNumStr != origNumericDigits {
		t.Errorf("GetIntNumStrAbsValueStr() on clone returned\n"+
			"expected = %s\nactual = %s", origNumericDigits, destNumStr)
	}

	return
}

// TestNumStrIntDto_CopyIn_00010 verifies that CopyIn() on a nil
// pointer receiver returns an error instead of panicking.
func TestNumStrIntDto_CopyIn_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	err = nsIntDto.CopyIn(sourceDto)

	if err == nil {
		t.Errorf("CopyIn() on nil receiver should have returned error\n" +
			"Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_CopyIn_00020 verifies that CopyIn() with a nil
// source parameter returns an error instead of panicking.
func TestNumStrIntDto_CopyIn_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.CopyIn(nil)

	if err == nil {
		t.Errorf("CopyIn() with nil source should have returned error\n" +
			"Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_CopyIn_00030 verifies that CopyIn() of a valid
// positive integer object copies all member variable values correctly.
func TestNumStrIntDto_CopyIn_00030(t *testing.T) {

	baseStr := "12345"

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = destinationDto.CopyIn(sourceDto)

	if err != nil {
		t.Errorf("CopyIn() returned error\nError = %v", err)
		return
	}

	actualAbsValStr, err := destinationDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	if actualAbsValStr != baseStr {
		t.Errorf("abs value mismatch\nexpected = %s\nactual = %s",
			baseStr, actualAbsValStr)
		return
	}

	actualSignType, err := destinationDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() returned error\nError = %v", err)
		return
	}

	if !actualSignType.IsPositive() {
		t.Errorf("expected destination sign to be positive\n"+
			"got sign = %s", actualSignType.String())
		return
	}

	return
}

// TestNumStrIntDto_CopyIn_00040 verifies that CopyIn() of a valid
// negative integer object copies the negative sign flag correctly.
func TestNumStrIntDto_CopyIn_00040(t *testing.T) {

	baseStr := "-9876"

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = destinationDto.CopyIn(sourceDto)

	if err != nil {
		t.Errorf("CopyIn() returned error\nError = %v", err)
		return
	}

	actualHasLeadingMinus, err := destinationDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() returned error\nError = %v", err)
		return
	}

	if !actualHasLeadingMinus {
		t.Errorf("expected destination to have leading minus sign\n"+
			"got hasLeadingMinus = %v", actualHasLeadingMinus)
		return
	}

	actualIsNegative, err := destinationDto.GetIsNegativeValue()

	if err != nil {
		t.Errorf("GetIsNegativeValue() returned error\nError = %v", err)
		return
	}

	if !actualIsNegative {
		t.Errorf("expected destination to be negative value\n"+
			"got isNegative = %v", actualIsNegative)
		return
	}

	return
}

// TestNumStrIntDto_CopyIn_00050 verifies that CopyIn() of a valid
// zero-valued integer object copies the zero-value flag correctly.
func TestNumStrIntDto_CopyIn_00050(t *testing.T) {

	baseStr := "0"

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = destinationDto.CopyIn(sourceDto)

	if err != nil {
		t.Errorf("CopyIn() returned error\nError = %v", err)
		return
	}

	actualValueIsZero, err := destinationDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() returned error\nError = %v", err)
		return
	}

	if !actualValueIsZero {
		t.Errorf("expected destination valueIsZero = true\n"+
			"got valueIsZero = %v", actualValueIsZero)
		return
	}

	return
}

// TestNumStrIntDto_CopyIn_00060 verifies that CopyIn() of a valid
// minus-one integer object copies the minus-one flag correctly.
func TestNumStrIntDto_CopyIn_00060(t *testing.T) {

	baseStr := "-1"

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = destinationDto.CopyIn(sourceDto)

	if err != nil {
		t.Errorf("CopyIn() returned error\nError = %v", err)
		return
	}

	actualValueIsMinusOne, err := destinationDto.GetValueIsMinusOne()

	if err != nil {
		t.Errorf("GetValueIsMinusOne() returned error\nError = %v", err)
		return
	}

	if !actualValueIsMinusOne {
		t.Errorf("expected destination valueIsMinusOne = true\n"+
			"got valueIsMinusOne = %v", actualValueIsMinusOne)
		return
	}

	return
}

// TestNumStrIntDto_CopyIn_00070 verifies that CopyIn() of a valid
// plus-one integer object copies the plus-one flag correctly.
func TestNumStrIntDto_CopyIn_00070(t *testing.T) {

	baseStr := "+1"

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = destinationDto.CopyIn(sourceDto)

	if err != nil {
		t.Errorf("CopyIn() returned error\nError = %v", err)
		return
	}

	actualValueIsPlusOne, err := destinationDto.GetValueIsPlusOne()

	if err != nil {
		t.Errorf("GetValueIsPlusOne() returned error\nError = %v", err)
		return
	}

	if !actualValueIsPlusOne {
		t.Errorf("expected destination valueIsPlusOne = true\n"+
			"got valueIsPlusOne = %v", actualValueIsPlusOne)
		return
	}

	return
}

// TestNumStrIntDto_CopyIn_00080 verifies that CopyIn() produces an
// independent copy - mutating the source after CopyIn() does not
// affect the destination.
func TestNumStrIntDto_CopyIn_00080(t *testing.T) {

	baseStr := "-555"

	sourceDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := sourceDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = destinationDto.CopyIn(sourceDto)

	if err != nil {
		t.Errorf("CopyIn() returned error\nError = %v", err)
		return
	}

	err = sourceDto.SetPureIntDigits("99999", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() on source returned error\nError = %v", err)
		return
	}

	actualAbsValStr, err := destinationDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedAbsValStr := "555"

	if actualAbsValStr != expectedAbsValStr {
		t.Errorf("destination abs value changed after source mutation\n"+
			"expected = %s\nactual = %s", expectedAbsValStr, actualAbsValStr)
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00010 verifies that CopyOut() on a nil
// pointer receiver returns an error instead of panicking.
func TestNumStrIntDto_CopyOut_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.CopyOut(destinationDto)

	if err == nil {
		t.Errorf("CopyOut() on nil receiver should have returned error\n" +
			"Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00020 verifies that CopyOut() with a nil
// destination parameter returns an error instead of panicking.
func TestNumStrIntDto_CopyOut_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	err = nsIntDto.CopyOut(nil)

	if err == nil {
		t.Errorf("CopyOut() with nil destination should have returned error\n" +
			"Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00030 verifies that CopyOut() of a valid
// positive integer object copies all member variable values correctly.
func TestNumStrIntDto_CopyOut_00030(t *testing.T) {

	baseStr := "12345"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = nsIntDto.CopyOut(destinationDto)

	if err != nil {
		t.Errorf("CopyOut() returned error\nError = %v", err)
		return
	}

	actualAbsValStr, err := destinationDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	if actualAbsValStr != baseStr {
		t.Errorf("abs value mismatch\nexpected = %s\nactual = %s",
			baseStr, actualAbsValStr)
		return
	}

	actualSignType, err := destinationDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() returned error\nError = %v", err)
		return
	}

	if !actualSignType.IsPositive() {
		t.Errorf("expected destination sign to be positive\n"+
			"got sign = %s", actualSignType.String())
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00040 verifies that CopyOut() of a valid
// negative integer object copies the negative sign flag correctly.
func TestNumStrIntDto_CopyOut_00040(t *testing.T) {

	baseStr := "-9876"

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = nsIntDto.CopyOut(destinationDto)

	if err != nil {
		t.Errorf("CopyOut() returned error\nError = %v", err)
		return
	}

	actualHasLeadingMinus, err := destinationDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() returned error\nError = %v", err)
		return
	}

	if !actualHasLeadingMinus {
		t.Errorf("expected destination to have leading minus sign\n"+
			"got hasLeadingMinus = %v", actualHasLeadingMinus)
		return
	}

	actualIsNegative, err := destinationDto.GetIsNegativeValue()

	if err != nil {
		t.Errorf("GetIsNegativeValue() returned error\nError = %v", err)
		return
	}

	if !actualIsNegative {
		t.Errorf("expected destination to be negative value\n"+
			"got isNegative = %v", actualIsNegative)
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00050 verifies that CopyOut() of a valid
// zero-valued integer object copies the zero-value flag correctly.
func TestNumStrIntDto_CopyOut_00050(t *testing.T) {

	baseStr := "0"

	thousandsSeparatorStr := ","

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = nsIntDto.CopyOut(destinationDto)

	if err != nil {
		t.Errorf("CopyOut() returned error\nError = %v", err)
		return
	}

	actualValueIsZero, err := destinationDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() returned error\nError = %v", err)
		return
	}

	if !actualValueIsZero {
		t.Errorf("expected destination valueIsZero = true\n"+
			"got valueIsZero = %v", actualValueIsZero)
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00060 verifies that CopyOut() of a valid
// minus-one integer object copies the minus-one flag correctly.
func TestNumStrIntDto_CopyOut_00060(t *testing.T) {

	baseStr := "-1"

	thousandsSeparatorStr := ","

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = nsIntDto.CopyOut(destinationDto)

	if err != nil {
		t.Errorf("CopyOut() returned error\nError = %v", err)
		return
	}

	actualValueIsMinusOne, err := destinationDto.GetValueIsMinusOne()

	if err != nil {
		t.Errorf("GetValueIsMinusOne() returned error\nError = %v", err)
		return
	}

	if !actualValueIsMinusOne {
		t.Errorf("expected destination valueIsMinusOne = true\n"+
			"got valueIsMinusOne = %v", actualValueIsMinusOne)
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00070 verifies that CopyOut() of a valid
// plus-one integer object copies the plus-one flag correctly.
func TestNumStrIntDto_CopyOut_00070(t *testing.T) {

	baseStr := "+1"

	thousandsSeparatorStr := ","

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = nsIntDto.CopyOut(destinationDto)

	if err != nil {
		t.Errorf("CopyOut() returned error\nError = %v", err)
		return
	}

	actualValueIsPlusOne, err := destinationDto.GetValueIsPlusOne()

	if err != nil {
		t.Errorf("GetValueIsPlusOne() returned error\nError = %v", err)
		return
	}

	if !actualValueIsPlusOne {
		t.Errorf("expected destination valueIsPlusOne = true\n"+
			"got valueIsPlusOne = %v", actualValueIsPlusOne)
		return
	}

	return
}

// TestNumStrIntDto_CopyOut_00080 verifies that CopyOut() produces an
// independent copy - mutating the host after CopyOut() does not
// affect the destination.
func TestNumStrIntDto_CopyOut_00080(t *testing.T) {

	baseStr := "-555"

	thousandsSeparatorStr := ","

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits(baseStr, "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\n"+
			"baseStr = %s\nError = %v", baseStr, err)
		return
	}

	destinationDto := new(NumStrIntDto).NewNumStrIntDto()

	err = nsIntDto.CopyOut(destinationDto)

	if err != nil {
		t.Errorf("CopyOut() returned error\nError = %v", err)
		return
	}

	err = nsIntDto.SetPureIntDigits("99999", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() on host returned error\nError = %v", err)
		return
	}

	actualAbsValStr, err := destinationDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedAbsValStr := "555"

	if actualAbsValStr != expectedAbsValStr {
		t.Errorf("destination abs value changed after host mutation\n"+
			"expected = %s\nactual = %s", expectedAbsValStr, actualAbsValStr)
		return
	}

	return
}
