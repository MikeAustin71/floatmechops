package floatmech

import (
	"testing"
)

func TestNumStrFracDto_CloneOnError_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	if cloneNumStrFracDto == nsFracDto {
		t.Errorf("expected clone pointer to differ from host pointer, got identical pointers")
		return
	}

	if !cloneNumStrFracDto.IsValidNoError() {
		t.Errorf("expected clone to be valid, got invalid clone")
		return
	}

	return
}

func TestNumStrFracDto_CloneOnError_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	hasLeadingMinusSign, err := cloneNumStrFracDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() got error: %v", err)
		return
	}

	if !hasLeadingMinusSign {
		t.Errorf("expected clone hasLeadingMinusSign = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_CloneOnError_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	numSignType, err := cloneNumStrFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected clone numeric sign type pointer to be non-nil, got nil")
		return
	}

	if numSignType.String() != "Negative" {
		t.Errorf("expected clone numeric sign = %s, got %s",
			NegativeSign.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_CloneOnError_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("+1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	numFracDigits, err := cloneNumStrFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 1 {
		t.Errorf("expected clone numFracDigits = 1, got %d", numFracDigits)
		return
	}

	valueIsOne, err := cloneNumStrFracDto.GetValueIsOne()

	if err != nil {
		t.Errorf("GetValueIsOne() got error: %v", err)
		return
	}

	if !valueIsOne {
		t.Errorf("expected clone valueIsOne = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_CloneOnError_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	valueIsZero, err := cloneNumStrFracDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() got error: %v", err)
		return
	}

	if !valueIsZero {
		t.Errorf("expected clone valueIsZero = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_CloneOnError_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetDecimalSeparatorStr(",")

	if err != nil {
		t.Errorf("SetDecimalSeparatorStr() got error: %v", err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	decSepStr, err := cloneNumStrFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != "," {
		t.Errorf("expected clone decimal separator = %q, got %q", ",", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_CloneOnError_00070(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	_, err := nilNumStrFracDto.CloneOnError()

	if err == nil {
		t.Errorf("CloneOnError() with nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_CloneOnError_00080(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	_, err := nsFracDto.CloneOnError()

	if err == nil {
		t.Errorf("CloneOnError() with zero-valued (invalid) object returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepRunes, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() got error: %v", err)
		return
	}

	if len(decSepRunes) != 1 {
		t.Errorf("expected len(decSepRunes) = 1, got %d", len(decSepRunes))
		return
	}

	if decSepRunes[0] != '.' {
		t.Errorf("expected decSepRunes[0] = %q, got %q", '.', decSepRunes[0])
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ",")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepRunes, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() got error: %v", err)
		return
	}

	if len(decSepRunes) != 1 {
		t.Errorf("expected len(decSepRunes) = 1, got %d", len(decSepRunes))
		return
	}

	if decSepRunes[0] != ',' {
		t.Errorf("expected decSepRunes[0] = %q, got %q", ',', decSepRunes[0])
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".;")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepRunes, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() got error: %v", err)
		return
	}

	if len(decSepRunes) != 2 {
		t.Errorf("expected len(decSepRunes) = 2, got %d", len(decSepRunes))
		return
	}

	if decSepRunes[0] != '.' || decSepRunes[1] != ';' {
		t.Errorf("expected decSepRunes = %q, got %q", ".;", string(decSepRunes))
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", "")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepRunes, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() got error: %v", err)
		return
	}

	if len(decSepRunes) != 1 {
		t.Errorf("expected len(decSepRunes) = 1 (default '.'), got %d", len(decSepRunes))
		return
	}

	if decSepRunes[0] != '.' {
		t.Errorf("expected decSepRunes[0] = %q (default), got %q", '.', decSepRunes[0])
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".;")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepRunes1, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() got error: %v", err)
		return
	}

	decSepRunes2, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() (2nd call) got error: %v", err)
		return
	}

	if len(decSepRunes1) != len(decSepRunes2) {
		t.Errorf("expected repeated calls to return equal lengths, got %d and %d",
			len(decSepRunes1), len(decSepRunes2))
		return
	}

	for i := range decSepRunes1 {
		if decSepRunes1[i] != decSepRunes2[i] {
			t.Errorf("expected decSepRunes1[%d] = %q, got %q",
				i, decSepRunes1[i], decSepRunes2[i])
			return
		}
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00060(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	decSepRunes, err := nilNumStrFracDto.GetFracDecimalSeparatorRunes()

	if err == nil {
		t.Errorf("GetFracDecimalSeparatorRunes() with nil receiver returned nil error; want non-nil error")
		return
	}

	if len(decSepRunes) != 0 {
		t.Errorf("expected len(decSepRunes) = 0, got %d", len(decSepRunes))
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00070(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	decSepRunes, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err == nil {
		t.Errorf("GetFracDecimalSeparatorRunes() with zero-valued (invalid) object returned nil error; want non-nil error")
		return
	}

	if len(decSepRunes) != 0 {
		t.Errorf("expected len(decSepRunes) = 0, got %d", len(decSepRunes))
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorRunes_00080(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepRunes, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() got error: %v", err)
		return
	}

	if len(decSepRunes) != 1 {
		t.Errorf("expected len(decSepRunes) = 1, got %d", len(decSepRunes))
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	decSepRunes, err = nsFracDto.GetFracDecimalSeparatorRunes()

	if err == nil {
		t.Errorf("GetFracDecimalSeparatorRunes() after SetInvalid() returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != "." {
		t.Errorf("expected decSepStr = %q, got %q", ".", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ",")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != "," {
		t.Errorf("expected decSepStr = %q, got %q", ",", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".;")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != ".;" {
		t.Errorf("expected decSepStr = %q, got %q", ".;", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", "")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != "." {
		t.Errorf("expected decSepStr = %q (default), got %q", ".", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", "abc")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != "abc" {
		t.Errorf("expected decSepStr = %q, got %q", "abc", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00060(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	decSepStr, err := nilNumStrFracDto.GetFracDecimalSeparatorStr()

	if err == nil {
		t.Errorf("GetFracDecimalSeparatorStr() with nil receiver returned nil error; want non-nil error")
		return
	}

	if decSepStr != "" {
		t.Errorf("expected decSepStr = %q, got %q", "", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00070(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err == nil {
		t.Errorf("GetFracDecimalSeparatorStr() with zero-valued (invalid) object returned nil error; want non-nil error")
		return
	}

	if decSepStr != "" {
		t.Errorf("expected decSepStr = %q, got %q", "", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracDecimalSeparatorStr_00080(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != "." {
		t.Errorf("expected decSepStr = %q, got %q", ".", decSepStr)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	decSepStr, err = nsFracDto.GetFracDecimalSeparatorStr()

	if err == nil {
		t.Errorf("GetFracDecimalSeparatorStr() after SetInvalid() returned nil error; want non-nil error")
		return
	}

	if decSepStr != "" {
		t.Errorf("expected decSepStr = %q after SetInvalid(), got %q", "", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer, got nil")
		return
	}

	if numSignType.String() != "Negative" {
		t.Errorf("expected numeric sign = %s, got %s",
			NegativeSign.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer, got nil")
		return
	}

	if numSignType.String() != PositiveSign.String() {
		t.Errorf("expected numeric sign = %s, got %s",
			PositiveSign.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer, got nil")
		return
	}

	if numSignType.String() != "Negative" {
		t.Errorf("expected numeric sign = %s for '(123)', got %s",
			NegativeSign.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer, got nil")
		return
	}

	if numSignType.String() != PositiveSign.String() {
		t.Errorf("expected numeric sign = %s for zero value, got %s",
			PositiveSign.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("+1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer, got nil")
		return
	}

	if numSignType.String() != PositiveSign.String() {
		t.Errorf("expected numeric sign = %s for '+1', got %s",
			PositiveSign.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer, got nil")
		return
	}

	if numSignType.String() != "Negative" {
		t.Errorf("expected numeric sign = %s for '-1', got %s",
			NegativeSign.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00070(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	numSignType, err := nilNumStrFracDto.GetNumericSignType()

	if err == nil {
		t.Errorf("GetNumericSignType() with nil receiver returned nil error; want non-nil error")
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil invalid numeric sign type pointer on nil receiver, got nil")
		return
	}

	if numSignType.String() != InvalidNumericSignState.String() {
		t.Errorf("expected numeric sign = %s on nil receiver, got %s",
			InvalidNumericSignState.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00080(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	numSignType, err := nsFracDto.GetNumericSignType()

	if err == nil {
		t.Errorf("GetNumericSignType() with zero-valued (invalid) object returned nil error; want non-nil error")
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil invalid numeric sign type pointer on zero-valued object, got nil")
		return
	}

	if numSignType.String() != InvalidNumericSignState.String() {
		t.Errorf("expected numeric sign = %s on zero-valued object, got %s",
			InvalidNumericSignState.String(), numSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00090(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() got error: %v", err)
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer, got nil")
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	cloneSignType, err := cloneNumStrFracDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() on clone got error: %v", err)
		return
	}

	if cloneSignType == nil {
		t.Errorf("expected non-nil numeric sign type pointer on clone, got nil")
		return
	}

	if *cloneSignType != *numSignType {
		t.Errorf("expected clone numeric sign (%s) to equal host numeric sign (%s)",
			numSignType.String(), cloneSignType.String())
		return
	}

	return
}

func TestNumStrFracDto_GetNumericSignType_00100(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(456)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	numSignType, err := nsFracDto.GetNumericSignType()

	if err == nil {
		t.Errorf("GetNumericSignType() after SetInvalid() returned nil error; want non-nil error")
		return
	}

	if numSignType == nil {
		t.Errorf("expected non-nil invalid numeric sign type pointer after SetInvalid(), got nil")
		return
	}

	if numSignType.String() != InvalidNumericSignState.String() {
		t.Errorf("expected numeric sign = %s after SetInvalid(), got %s",
			InvalidNumericSignState.String(), numSignType.String())
		return
	}

	return
}
