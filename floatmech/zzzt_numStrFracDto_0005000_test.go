package floatmech

import "testing"

func TestNumStrFracDto_NumStrSymbolDto_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123456)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	var flagValue bool

	flagValue, err = nsFracDto.effectiveNumStrSymbols.GetHasLeadingTrailingParenSigns()

	if err != nil {
		t.Errorf("effectiveNumStrSymbols.GetHasLeadingTrailingParenSigns() got error:\n"+
			" %v", err)
		return
	}

	if flagValue != true {
		t.Errorf("effectiveNumStrSymbols.GetHasLeadingTrailingParenSigns()\n"+
			"Expected flagValue == true\n"+
			"Instead, flagValue == %v\n", flagValue)

		return
	}

	return
}
