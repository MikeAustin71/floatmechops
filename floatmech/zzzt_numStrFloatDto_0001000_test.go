package floatmech

import "testing"

func TestNumStrFloatDto_00010(t *testing.T) {

	// Testing ExtendFracDigitsWithZero

	initialFloatStr := "6.81"

	deltaExtension := uint(4)

	expectedFloatStr := "6.810000"

	numFloatStr := new(NumStrFloatDto).NewNumStrFloatDto()

	decimalSeparatorStr := "."

	thousandsSeparatorStr := ","

	err := numFloatStr.SetNumStrFloat(
		initialFloatStr, decimalSeparatorStr, thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetNumStrFloat failed with error\n"+
			"initialFloatStr= %s \n"+
			"decimalSeparatorStr= %s \n"+
			"Error: %s", initialFloatStr, decimalSeparatorStr, err)
		return
	}

	actualFloatStr, err := numFloatStr.GetAbsValFloatNumStr()

	if err != nil {
		t.Errorf("GetAbsValFloatNumStr failed with error\n"+
			"Error: %s", err)
		return
	}

	if actualFloatStr != initialFloatStr {
		t.Errorf("Error: actualFloatStr != initialFloatStr\n"+
			"actualFloatStr = %s\n"+
			"expectedFloatStr = %s", actualFloatStr, initialFloatStr)

		return
	}

	err = numFloatStr.ExtendFracDigitsWithZero(deltaExtension)

	if err != nil {
		t.Errorf("ExtendFracDigitsWithZero failed with error\n"+
			"deltaExtension= %d \n"+
			"Error: %s", deltaExtension, err)
		return
	}

	finalFloatStr, err := numFloatStr.GetAbsValFloatNumStr()

	if err != nil {
		t.Errorf("GetAbsValFloatNumStr failed with error on 'finalFloatStr'.\n"+
			"Error: %s", err)
		return
	}

	if finalFloatStr != expectedFloatStr {
		t.Errorf("Error: finalFloatStr != expectedFloatStr\n"+
			"finalFloatStr = %s\n"+
			"expectedFloatStr = %s", finalFloatStr, expectedFloatStr)
	}

	return
}

func TestNumStrFloatDto_00020(t *testing.T) {

	// Testing ExtendFracDigitsWithZero

	initialFloatStr := "6.0"

	deltaExtension := uint(4)

	expectedFloatStr := "6.00000"

	numFloatStr := new(NumStrFloatDto).NewNumStrFloatDto()

	decimalSeparatorStr := "."

	thousandsSeparatorStr := ","

	err := numFloatStr.SetNumStrFloat(
		initialFloatStr, decimalSeparatorStr, thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetNumStrFloat failed with error\n"+
			"initialFloatStr= %s \n"+
			"decimalSeparatorStr= %s \n"+
			"Error: %s", initialFloatStr, decimalSeparatorStr, err)
		return
	}

	actualFloatStr, err := numFloatStr.GetAbsValFloatNumStr()

	if err != nil {
		t.Errorf("GetAbsValFloatNumStr failed with error\n"+
			"Error: %s", err)
		return
	}

	if actualFloatStr != initialFloatStr {
		t.Errorf("Error: actualFloatStr != initialFloatStr\n"+
			"actualFloatStr = %s\n"+
			"expectedFloatStr = %s", actualFloatStr, initialFloatStr)

		return
	}

	err = numFloatStr.ExtendFracDigitsWithZero(deltaExtension)

	if err != nil {
		t.Errorf("ExtendFracDigitsWithZero failed with error\n"+
			"deltaExtension= %d \n"+
			"Error: %s", deltaExtension, err)
		return
	}

	finalFloatStr, err := numFloatStr.GetAbsValFloatNumStr()

	if err != nil {
		t.Errorf("GetAbsValFloatNumStr failed with error on 'finalFloatStr'.\n"+
			"Error: %s", err)
		return
	}

	if finalFloatStr != expectedFloatStr {
		t.Errorf("Error: finalFloatStr != expectedFloatStr\n"+
			"finalFloatStr = %s\n"+
			"expectedFloatStr = %s", finalFloatStr, expectedFloatStr)
	}

	return
}
