package floatmech

import (
	"testing"
)

func TestNumStrFracDto_CloneNoError_00010(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	clonedNumStrFracDto := nilNumStrFracDto.CloneNoError()

	if clonedNumStrFracDto == nil {
		t.Errorf("Clone() on nil receiver returned nil pointer; want newly allocated zero-valued object")
		return
	}

	numFracDigits, err := clonedNumStrFracDto.GetNumberOfFracDigits()

	if err == nil {
		t.Errorf("Clone() on nil receiver produced object; " +
			"GetNumberOfFracDigits() unexpectedly succeeded on invalid clone")
		return
	}

	if numFracDigits != 0 {
		t.Errorf("expected numFracDigits = 0, got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_CloneNoError_00020(t *testing.T) {

	invalidNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	_ = invalidNumStrFracDto.SetInvalid()

	clonedNumStrFracDto := invalidNumStrFracDto.CloneNoError()

	if clonedNumStrFracDto == nil {
		t.Errorf("Clone() returned nil pointer; want non-nil invalid object")
		return
	}

	isValid, err := clonedNumStrFracDto.IsValidOnError()

	if err == nil && isValid {
		t.Errorf("expected clone of invalid object to be invalid; got isValid = true")
		return
	}

	if err == nil {
		t.Errorf("expected validation error from invalid clone; got nil error")
		return
	}

	return
}

func TestNumStrFracDto_CloneNoError_00030(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("12345", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	clonedNumStrFracDto := hostNumStrFracDto.CloneNoError()

	if clonedNumStrFracDto == nil {
		t.Errorf("Clone() returned nil pointer; want non-nil clone")
		return
	}

	if clonedNumStrFracDto == hostNumStrFracDto {
		t.Errorf("Clone() returned same pointer as host; want distinct object")
		return
	}

	fracDigitsStr, err := clonedNumStrFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "12345" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "12345", fracDigitsStr)
		return
	}

	numFracDigits, err := clonedNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 5 {
		t.Errorf("expected numFracDigits = 5, got %d", numFracDigits)
		return
	}

	valueIsZero, err := clonedNumStrFracDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() got error: %v", err)
		return
	}

	if valueIsZero {
		t.Errorf("expected valueIsZero = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_CloneNoError_00040(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("-1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	clonedNumStrFracDto := hostNumStrFracDto.CloneNoError()

	if clonedNumStrFracDto == nil {
		t.Errorf("Clone() returned nil pointer; want non-nil clone")
		return
	}

	hasLeadingMinusSign, err := clonedNumStrFracDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() got error: %v", err)
		return
	}

	if !hasLeadingMinusSign {
		t.Errorf("expected hasLeadingMinusSign = true, got false")
		return
	}

	valueIsOne, err := clonedNumStrFracDto.GetValueIsOne()

	if err != nil {
		t.Errorf("GetValueIsOne() got error: %v", err)
		return
	}

	if !valueIsOne {
		t.Errorf("expected valueIsOne = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_CloneNoError_00050(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	clonedNumStrFracDto := hostNumStrFracDto.CloneNoError()

	if clonedNumStrFracDto == nil {
		t.Errorf("Clone() returned nil pointer; want non-nil clone")
		return
	}

	valueIsZero, err := clonedNumStrFracDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() got error: %v", err)
		return
	}

	if !valueIsZero {
		t.Errorf("expected valueIsZero = true, got false")
		return
	}

	fracDigitsStr, err := clonedNumStrFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "0" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "0", fracDigitsStr)
		return
	}

	return
}

func TestNumStrFracDto_CloneNoError_00060(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("7", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	clonedNumStrFracDto := hostNumStrFracDto.CloneNoError()

	if clonedNumStrFracDto == nil {
		t.Errorf("Clone() returned nil pointer; want non-nil clone")
		return
	}

	err = clonedNumStrFracDto.ExtendFracDigitsWithZero(3)

	if err != nil {
		t.Errorf("ExtendFracDigitsWithZero() got error: %v", err)
		return
	}

	clonedNumFracDigits, err := clonedNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if clonedNumFracDigits != 4 {
		t.Errorf("expected cloned numFracDigits = 4, got %d", clonedNumFracDigits)
		return
	}

	hostNumFracDigits, err := hostNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() on host got error: %v", err)
		return
	}

	if hostNumFracDigits != 1 {
		t.Errorf("expected host numFracDigits = 1 (unchanged), got %d", hostNumFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_CopyIn_00010(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	sourceNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := sourceNumStrFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nilNumStrFracDto.CopyIn(sourceNumStrFracDto)

	if err == nil {
		t.Errorf("CopyIn() with nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_CopyIn_00020(t *testing.T) {

	receivingNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	var nilSourceNumStrFracDto *NumStrFracDto

	err := receivingNumStrFracDto.CopyIn(nilSourceNumStrFracDto)

	if err == nil {
		t.Errorf("CopyIn(nil source) returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_CopyIn_00030(t *testing.T) {

	receivingNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	invalidSourceNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	_ = invalidSourceNumStrFracDto.SetInvalid()

	err := receivingNumStrFracDto.CopyIn(invalidSourceNumStrFracDto)

	if err == nil {
		t.Errorf("CopyIn(invalid source) returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_CopyIn_00040(t *testing.T) {

	sourceNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := sourceNumStrFracDto.SetPureFracDigits("6789", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	receivingNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err = receivingNumStrFracDto.CopyIn(sourceNumStrFracDto)

	if err != nil {
		t.Errorf("CopyIn() got error: %v", err)
		return
	}

	fracDigitsStr, err := receivingNumStrFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "6789" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "6789", fracDigitsStr)
		return
	}

	numFracDigits, err := receivingNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 4 {
		t.Errorf("expected numFracDigits = 4, got %d", numFracDigits)
		return
	}

	valueIsZero, err := receivingNumStrFracDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() got error: %v", err)
		return
	}

	if valueIsZero {
		t.Errorf("expected valueIsZero = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_CopyIn_00050(t *testing.T) {

	sourceNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := sourceNumStrFracDto.SetPureFracDigits("-1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	receivingNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err = receivingNumStrFracDto.CopyIn(sourceNumStrFracDto)

	if err != nil {
		t.Errorf("CopyIn() got error: %v", err)
		return
	}

	hasLeadingMinusSign, err := receivingNumStrFracDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() got error: %v", err)
		return
	}

	if !hasLeadingMinusSign {
		t.Errorf("expected hasLeadingMinusSign = true, got false")
		return
	}

	valueIsOne, err := receivingNumStrFracDto.GetValueIsOne()

	if err != nil {
		t.Errorf("GetValueIsOne() got error: %v", err)
		return
	}

	if !valueIsOne {
		t.Errorf("expected valueIsOne = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_CopyIn_00060(t *testing.T) {

	sourceNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := sourceNumStrFracDto.SetPureFracDigits("25", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	receivingNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err = receivingNumStrFracDto.SetPureFracDigits("99999", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() on host got error: %v", err)
		return
	}

	err = receivingNumStrFracDto.CopyIn(sourceNumStrFracDto)

	if err != nil {
		t.Errorf("CopyIn() got error: %v", err)
		return
	}

	fracDigitsStr, err := receivingNumStrFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "25" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "25", fracDigitsStr)
		return
	}

	numFracDigits, err := receivingNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 2 {
		t.Errorf("expected numFracDigits = 2, got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_CopyOut_00010(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	destinationNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nilNumStrFracDto.CopyOut(destinationNumStrFracDto)

	if err == nil {
		t.Errorf("CopyOut() with nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_CopyOut_00020(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = hostNumStrFracDto.CopyOut(nil)

	if err == nil {
		t.Errorf("CopyOut(nil destination) returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_CopyOut_00030(t *testing.T) {

	invalidHostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	_ = invalidHostNumStrFracDto.SetInvalid()

	destinationNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := invalidHostNumStrFracDto.CopyOut(destinationNumStrFracDto)

	if err == nil {
		t.Errorf("CopyOut(invalid host) returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_CopyOut_00040(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("6789", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	destinationNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err = hostNumStrFracDto.CopyOut(destinationNumStrFracDto)

	if err != nil {
		t.Errorf("CopyOut() got error: %v", err)
		return
	}

	fracDigitsStr, err := destinationNumStrFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "6789" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "6789", fracDigitsStr)
		return
	}

	numFracDigits, err := destinationNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 4 {
		t.Errorf("expected numFracDigits = 4, got %d", numFracDigits)
		return
	}

	valueIsZero, err := destinationNumStrFracDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() got error: %v", err)
		return
	}

	if valueIsZero {
		t.Errorf("expected valueIsZero = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_CopyOut_00050(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("-1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	destinationNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err = hostNumStrFracDto.CopyOut(destinationNumStrFracDto)

	if err != nil {
		t.Errorf("CopyOut() got error: %v", err)
		return
	}

	hasLeadingMinusSign, err := destinationNumStrFracDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() got error: %v", err)
		return
	}

	if !hasLeadingMinusSign {
		t.Errorf("expected hasLeadingMinusSign = true, got false")
		return
	}

	valueIsOne, err := destinationNumStrFracDto.GetValueIsOne()

	if err != nil {
		t.Errorf("GetValueIsOne() got error: %v", err)
		return
	}

	if !valueIsOne {
		t.Errorf("expected valueIsOne = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_CopyOut_00060(t *testing.T) {

	hostNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := hostNumStrFracDto.SetPureFracDigits("7", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	destinationNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err = hostNumStrFracDto.CopyOut(destinationNumStrFracDto)

	if err != nil {
		t.Errorf("CopyOut() got error: %v", err)
		return
	}

	err = destinationNumStrFracDto.ExtendFracDigitsWithZero(2)

	if err != nil {
		t.Errorf("ExtendFracDigitsWithZero() got error: %v", err)
		return
	}

	destinationNumFracDigits, err := destinationNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if destinationNumFracDigits != 3 {
		t.Errorf("expected destination numFracDigits = 3, got %d", destinationNumFracDigits)
		return
	}

	hostNumFracDigits, err := hostNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() on host got error: %v", err)
		return
	}

	if hostNumFracDigits != 1 {
		t.Errorf("expected host numFracDigits = 1 (unchanged), got %d", hostNumFracDigits)
		return
	}

	return
}
