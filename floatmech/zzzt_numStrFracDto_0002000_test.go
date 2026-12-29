package floatmech

import (
	"testing"
)

func TestNumStrFracDto_ExtendFracDigitsWithZero_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.ExtendFracDigitsWithZero(3)

	if err != nil {
		t.Errorf("ExtendFracDigitsWithZero() got error: %v", err)
		return
	}

	fracDigitsStr, err := nsFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "123000" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "123000", fracDigitsStr)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 6 {
		t.Errorf("expected numFracDigits = 6, got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_ExtendFracDigitsWithZero_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("7", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.ExtendFracDigitsWithZero(0)

	if err != nil {
		t.Errorf("ExtendFracDigitsWithZero(0) got error: %v", err)
		return
	}

	fracDigitsStr, err := nsFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "7" {
		t.Errorf("expected fracDigitsStr = %q (no-op), got %q", "7", fracDigitsStr)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 1 {
		t.Errorf("expected numFracDigits = 1 (no-op), got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_ExtendFracDigitsWithZero_00030(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	err := nilNumStrFracDto.ExtendFracDigitsWithZero(2)

	if err == nil {
		t.Errorf("ExtendFracDigitsWithZero() with nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingMinusSign_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingMinusSign, err := nsFracDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() got error: %v", err)
		return
	}

	if !hasLeadingMinusSign {
		t.Errorf("expected hasLeadingMinusSign = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingMinusSign_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingMinusSign, err := nsFracDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() got error: %v", err)
		return
	}

	if hasLeadingMinusSign {
		t.Errorf("expected hasLeadingMinusSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingMinusSign_00030(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	hasLeadingMinusSign, err := nilNumStrFracDto.GetHasLeadingMinusSign()

	if err == nil {
		t.Errorf("GetHasLeadingMinusSign() with nil receiver returned nil error; want non-nil error")
		return
	}

	if hasLeadingMinusSign {
		t.Errorf("expected hasLeadingMinusSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingPlusSign_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("+123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingPlusSign, err := nsFracDto.GetHasLeadingPlusSign()

	if err != nil {
		t.Errorf("GetHasLeadingPlusSign() got error: %v", err)
		return
	}

	if !hasLeadingPlusSign {
		t.Errorf("expected hasLeadingPlusSign = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingPlusSign_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingPlusSign, err := nsFracDto.GetHasLeadingPlusSign()

	if err != nil {
		t.Errorf("GetHasLeadingPlusSign() got error: %v", err)
		return
	}

	if hasLeadingPlusSign {
		t.Errorf("expected hasLeadingPlusSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingPlusSign_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingPlusSign, err := nsFracDto.GetHasLeadingPlusSign()

	if err != nil {
		t.Errorf("GetHasLeadingPlusSign() got error: %v", err)
		return
	}

	if hasLeadingPlusSign {
		t.Errorf("expected hasLeadingPlusSign = false for '-123', got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingPlusSign_00040(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	hasLeadingPlusSign, err := nilNumStrFracDto.GetHasLeadingPlusSign()

	if err == nil {
		t.Errorf("GetHasLeadingPlusSign() with nil receiver returned nil error; want non-nil error")
		return
	}

	if hasLeadingPlusSign {
		t.Errorf("expected hasLeadingPlusSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingParenSign_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingParenSign, err := nsFracDto.GetHasLeadingParenSign()

	if err != nil {
		t.Errorf("GetHasLeadingParenSign() got error: %v", err)
		return
	}

	if !hasLeadingParenSign {
		t.Errorf("expected hasLeadingParenSign = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingParenSign_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingParenSign, err := nsFracDto.GetHasLeadingParenSign()

	if err != nil {
		t.Errorf("GetHasLeadingParenSign() got error: %v", err)
		return
	}

	if hasLeadingParenSign {
		t.Errorf("expected hasLeadingParenSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingParenSign_00030(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	hasLeadingParenSign, err := nilNumStrFracDto.GetHasLeadingParenSign()

	if err == nil {
		t.Errorf("GetHasLeadingParenSign() with nil receiver returned nil error; want non-nil error")
		return
	}

	if hasLeadingParenSign {
		t.Errorf("expected hasLeadingParenSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingTrailingParenSigns_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingTrailingParenSigns, err := nsFracDto.GetHasLeadingTrailingParenSigns()

	if err != nil {
		t.Errorf("GetHasLeadingTrailingParenSigns() got error: %v", err)
		return
	}

	if !hasLeadingTrailingParenSigns {
		t.Errorf("expected hasLeadingTrailingParenSigns = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingTrailingParenSigns_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasLeadingTrailingParenSigns, err := nsFracDto.GetHasLeadingTrailingParenSigns()

	if err != nil {
		t.Errorf("GetHasLeadingTrailingParenSigns() got error: %v", err)
		return
	}

	if hasLeadingTrailingParenSigns {
		t.Errorf("expected hasLeadingTrailingParenSigns = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingTrailingParenSigns_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	rawNumStrNumSymbols, err := nsFracDto.GetRawNumStrNumSymbols()

	if err != nil {
		t.Errorf("nsFracDto.GetRawNumStrNumSymbols() got error: %v", err)
		return
	}

	hasLeadingParenSign, err := rawNumStrNumSymbols.GetHasLeadingParenSign()

	if err != nil {
		t.Errorf("rawNumStrNumSymbols.GetHasLeadingParenSign() got error: %v", err)
		return
	}

	if !hasLeadingParenSign {
		t.Errorf("expected hasLeadingParenSign = true, got false")
		return
	}

	hasLeadingTrailingParenSigns, err := rawNumStrNumSymbols.GetHasLeadingTrailingParenSigns()

	if err != nil {
		t.Errorf("rawNumStrNumSymbols.GetHasLeadingTrailingParenSigns() got error: %v", err)
		return
	}

	if hasLeadingTrailingParenSigns {
		t.Errorf("expected hasLeadingTrailingParenSigns = false for '(123', got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasLeadingTrailingParenSigns_00040(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	hasLeadingTrailingParenSigns, err := nilNumStrFracDto.GetHasLeadingTrailingParenSigns()

	if err == nil {
		t.Errorf("GetHasLeadingTrailingParenSigns() with nil receiver returned nil error; want non-nil error")
		return
	}

	if hasLeadingTrailingParenSigns {
		t.Errorf("expected hasLeadingTrailingParenSigns = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasTrailingParenSign_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasTrailingParenSign, err := nsFracDto.GetHasTrailingParenSign()

	if err != nil {
		t.Errorf("GetHasTrailingParenSign() got error: %v", err)
		return
	}

	if !hasTrailingParenSign {
		t.Errorf("expected hasTrailingParenSign = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_GetHasTrailingParenSign_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	hasTrailingParenSign, err := nsFracDto.GetHasTrailingParenSign()

	if err != nil {
		t.Errorf("GetHasTrailingParenSign() got error: %v", err)
		return
	}

	if hasTrailingParenSign {
		t.Errorf("expected hasTrailingParenSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetHasTrailingParenSign_00030(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	hasTrailingParenSign, err := nilNumStrFracDto.GetHasTrailingParenSign()

	if err == nil {
		t.Errorf("GetHasTrailingParenSign() with nil receiver returned nil error; want non-nil error")
		return
	}

	if hasTrailingParenSign {
		t.Errorf("expected hasTrailingParenSign = false, got true")
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumStrAbsValue_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("12345", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsStr, err := nsFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "12345" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "12345", fracDigitsStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumStrAbsValue_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsStr, err := nsFracDto.GetFracNumStrAbsValue()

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

func TestNumStrFracDto_GetFracNumStrAbsValue_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsStr, err := nsFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "123" {
		t.Errorf("expected fracDigitsStr = %q (absolute value), got %q", "123", fracDigitsStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumStrAbsValue_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("+1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsStr, err := nsFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "1" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "1", fracDigitsStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumStrAbsValue_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("12x45", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsStr, err := nsFracDto.GetFracNumStrAbsValue()

	if err != nil {
		t.Errorf("GetFracNumStrAbsValue() got error: %v", err)
		return
	}

	if fracDigitsStr != "1245" {
		t.Errorf("expected fracDigitsStr = %q (non-digit characters skipped), got %q", "1245", fracDigitsStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumStrAbsValue_00060(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	fracDigitsStr, err := nilNumStrFracDto.GetFracNumStrAbsValue()

	if err == nil {
		t.Errorf("GetFracNumStrAbsValue() with nil receiver returned nil error; want non-nil error")
		return
	}

	if fracDigitsStr != "" {
		t.Errorf("expected fracDigitsStr = %q, got %q", "", fracDigitsStr)
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumRunesAbsValue_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("12345", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsRunes, err := nsFracDto.GetFracNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetFracNumRunesAbsValue() got error: %v", err)
		return
	}

	if len(fracDigitsRunes) != 5 {
		t.Errorf("expected len(fracDigitsRunes) = 5, got %d", len(fracDigitsRunes))
		return
	}

	if string(fracDigitsRunes) != "12345" {
		t.Errorf("expected fracDigitsRunes = %q, got %q", "12345", string(fracDigitsRunes))
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumRunesAbsValue_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsRunes, err := nsFracDto.GetFracNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetFracNumRunesAbsValue() got error: %v", err)
		return
	}

	if len(fracDigitsRunes) != 1 {
		t.Errorf("expected len(fracDigitsRunes) = 1, got %d", len(fracDigitsRunes))
		return
	}

	if fracDigitsRunes[0] != '0' {
		t.Errorf("expected fracDigitsRunes[0] = %q, got %q", '0', fracDigitsRunes[0])
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumRunesAbsValue_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsRunes, err := nsFracDto.GetFracNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetFracNumRunesAbsValue() got error: %v", err)
		return
	}

	if string(fracDigitsRunes) != "123" {
		t.Errorf("expected fracDigitsRunes = %q (absolute value), got %q", "123", string(fracDigitsRunes))
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumRunesAbsValue_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("+1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsRunes, err := nsFracDto.GetFracNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetFracNumRunesAbsValue() got error: %v", err)
		return
	}

	if len(fracDigitsRunes) != 1 {
		t.Errorf("expected len(fracDigitsRunes) = 1, got %d", len(fracDigitsRunes))
		return
	}

	if fracDigitsRunes[0] != '1' {
		t.Errorf("expected fracDigitsRunes[0] = %q, got %q", '1', fracDigitsRunes[0])
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumRunesAbsValue_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("12x45", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	fracDigitsRunes, err := nsFracDto.GetFracNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetFracNumRunesAbsValue() got error: %v", err)
		return
	}

	if string(fracDigitsRunes) != "1245" {
		t.Errorf("expected fracDigitsRunes = %q (non-digit characters skipped), got %q", "1245", string(fracDigitsRunes))
		return
	}

	return
}

func TestNumStrFracDto_GetFracNumRunesAbsValue_00060(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	fracDigitsRunes, err := nilNumStrFracDto.GetFracNumRunesAbsValue()

	if err == nil {
		t.Errorf("GetFracNumRunesAbsValue() with nil receiver returned nil error; want non-nil error")
		return
	}

	if len(fracDigitsRunes) != 0 {
		t.Errorf("expected len(fracDigitsRunes) = 0, got %d", len(fracDigitsRunes))
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 1 {
		t.Errorf("expected numFracDigits = 1, got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("7", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 1 {
		t.Errorf("expected numFracDigits = 1, got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 3 {
		t.Errorf("expected numFracDigits = 3, got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("1234567", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 7 {
		t.Errorf("expected numFracDigits = 7, got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-456", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 3 {
		t.Errorf("expected numFracDigits = 3 (leading sign not counted), got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(456)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 3 {
		t.Errorf("expected numFracDigits = 3 (paren signs not counted), got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00070(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("12x45", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err != nil {
		t.Errorf("GetNumberOfFracDigits() got error: %v", err)
		return
	}

	if numFracDigits != 4 {
		t.Errorf("expected numFracDigits = 4 (non-digit characters skipped), got %d", numFracDigits)
		return
	}

	return
}

func TestNumStrFracDto_GetNumberOfFracDigits_00080(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	numFracDigits, err := nilNumStrFracDto.GetNumberOfFracDigits()

	if err == nil {
		t.Errorf("GetNumberOfFracDigits() with nil receiver returned nil error; want non-nil error")
		return
	}

	if numFracDigits != 0 {
		t.Errorf("expected numFracDigits = 0, got %d", numFracDigits)
		return
	}

	return
}
