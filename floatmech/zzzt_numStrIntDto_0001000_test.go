package floatmech

import (
	"testing"
)

func TestNumericStrIntDto_SetPureIntDigits_010(t *testing.T) {
	tests := []struct {
		baseStr               string
		wantAbsValStr         string
		thousandsSeparatorStr string
		decimalSeparatorStr   string
		numSignType           NumericSignState
		valueIsZero           bool
		valueIsPlusOne        bool
		valueIsMinusOne       bool
		hasLeadingMinusSign   bool
		hasLeadingPlusSign    bool
		hasLeadingParenSign   bool
		hasTrailingParenSign  bool
	}{
		{
			baseStr:               "12345",
			wantAbsValStr:         "12345",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			numSignType:           NumericSignState(PositiveSign),
			valueIsZero:           false,
			valueIsPlusOne:        false,
			valueIsMinusOne:       false,
			hasLeadingMinusSign:   false,
			hasLeadingPlusSign:    false,
			hasLeadingParenSign:   false,
			hasTrailingParenSign:  false,
		},
		{
			baseStr:               "1",
			wantAbsValStr:         "1",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			numSignType:           NumericSignState(PositiveSign),
			valueIsZero:           false,
			valueIsPlusOne:        true,
			valueIsMinusOne:       false,
			hasLeadingMinusSign:   false,
			hasLeadingPlusSign:    false,
			hasLeadingParenSign:   false,
			hasTrailingParenSign:  false,
		},
		{
			baseStr:               "-123456",
			wantAbsValStr:         "-123456",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			numSignType:           NumericSignState(NegativeSign),
			valueIsZero:           false,
			valueIsPlusOne:        false,
			valueIsMinusOne:       false,
			hasLeadingMinusSign:   true,
			hasLeadingPlusSign:    false,
			hasLeadingParenSign:   false,
			hasTrailingParenSign:  false,
		},
		{
			baseStr:               "0",
			wantAbsValStr:         "0",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			numSignType:           NumericSignState(PositiveSign),
			valueIsZero:           true,
			valueIsPlusOne:        false,
			valueIsMinusOne:       false,
			hasLeadingMinusSign:   false,
			hasLeadingPlusSign:    false,
			hasLeadingParenSign:   false,
			hasTrailingParenSign:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.baseStr, func(t *testing.T) {

			numStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

			err := numStrIntDto.SetPureIntDigits(tt.baseStr, tt.decimalSeparatorStr, tt.thousandsSeparatorStr)

			if err != nil {
				t.Errorf("%v\n"+
					"SetPureIntDigits() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			baseNumSignType, err := numStrIntDto.GetNumericSignType()

			if err != nil {
				t.Errorf("%v\n"+"GetNumericSignType() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			if baseNumSignType.String() != tt.numSignType.String() {

				t.Errorf("%v\n"+
					"baseNumSignType != expectedNumSignType\n"+
					"Expected NumSignType = %v\n"+
					"got NumSignType = %v\n", tt.baseStr, tt.numSignType, baseNumSignType.String())

				return
			}

			actualValueIsZero, err := numStrIntDto.GetValueIsZero()

			if err != nil {
				t.Errorf("%v\n"+
					"numStrIntDto.GetValueIsZero() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			if tt.valueIsZero != actualValueIsZero {
				t.Errorf("%v\n"+
					"expectedValueIsZero = %v\n"+
					"gotValueIsZero = %v\n", tt.baseStr, tt.valueIsZero, actualValueIsZero)

				return
			}

			actualValueIsPlusOne, err := numStrIntDto.GetValueIsPlusOne()

			if err != nil {
				t.Errorf("%v\n"+
					"numStrIntDto.GetValueIsPlusOne() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
			}

			if tt.valueIsPlusOne != actualValueIsPlusOne {
				t.Errorf("%v\n"+
					"expectedValueIsPlusOne = %v\n"+
					"gotValueIsPlusOne = %v\n",
					tt.baseStr,
					tt.valueIsPlusOne,
					actualValueIsPlusOne)
				return
			}

			actualValueIsMinusOne, err := numStrIntDto.GetValueIsMinusOne()

			if err != nil {
				t.Errorf("%v\n"+
					"numStrIntDto.GetValueIsMinusOne() got error.\n"+
					"Error = %v\v", tt.baseStr, err)

				return
			}

			if tt.valueIsMinusOne != actualValueIsMinusOne {
				t.Errorf("%v\n"+
					"expectedValueIsMinusOne = %v\n"+
					"gotValueIsMinusOne = %v\n",
					tt.baseStr,
					tt.valueIsMinusOne,
					actualValueIsMinusOne)

				return
			}

			actualHasLeadingMinusSign, err := numStrIntDto.GetHasLeadingMinusSign()

			if err != nil {
				t.Errorf("%v\n"+
					"numStrIntDto.GetHasLeadingMinusSign() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			if tt.hasLeadingMinusSign != actualHasLeadingMinusSign {
				t.Errorf("%v\n"+
					"expectedHasLeadingMinusSign = %v\n"+
					"gotHasLeadingMinusSign = %v\n",
					tt.baseStr,
					tt.hasLeadingMinusSign,
					actualHasLeadingMinusSign)
				return
			}

			actualHasLeadingPlusSign, err := numStrIntDto.GetHasLeadingPlusSign()

			if err != nil {
				t.Errorf("%v\n"+
					"numStrIntDto.GetHasLeadingPlusSign() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			if tt.hasLeadingPlusSign != actualHasLeadingPlusSign {
				t.Errorf("%v\n"+
					"expectedHasLeadingPlusSign = %v\n"+
					"gotHasLeadingPlusSign = %v\n",
					tt.baseStr,
					tt.hasLeadingPlusSign,
					actualHasLeadingPlusSign)
				return
			}

			actualHasLeadingParenSign, err := numStrIntDto.GetHasLeadingParenSign()

			if err != nil {
				t.Errorf("%v\n"+
					"numStrIntDto.GetHasLeadingParenSign() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			if tt.hasLeadingParenSign != actualHasLeadingParenSign {
				t.Errorf("%v\n"+
					"expectedHasLeadingParenSign = %v\n"+
					"gotHasLeadingParenSign = %v\n",
					tt.baseStr,
					tt.hasLeadingParenSign,
					actualHasLeadingParenSign)
				return
			}

			actualHasTrailingParenSign, err := numStrIntDto.GetHasTrailingParenSign()

			if err != nil {
				t.Errorf("%v\n"+
					"numStrIntDto.GetHasTrailingParenSign() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			if tt.hasTrailingParenSign != actualHasTrailingParenSign {
				t.Errorf("%v\n"+
					"expectedHasLeadingParenSign = %v\n"+
					"gotHasLeadingParenSign = %v\n",
					tt.baseStr,
					tt.hasTrailingParenSign,
					actualHasTrailingParenSign)
				return
			}

			var expectedHasLeadingAndTrailingParenSigns bool

			if tt.hasLeadingParenSign && tt.hasTrailingParenSign {
				expectedHasLeadingAndTrailingParenSigns = true
			} else {
				expectedHasLeadingAndTrailingParenSigns = false
			}

			actualHasLeadingAndTrailingParenSigns, err :=
				numStrIntDto.GetHasLeadingTrailingParenSigns()

			if err != nil {
				t.Errorf("%v\n"+
					"GetHasLeadingTrailingParenSigns() got error.\n"+
					"Error = %v\v", tt.baseStr, err)
				return
			}

			if expectedHasLeadingAndTrailingParenSigns != actualHasLeadingAndTrailingParenSigns {
				t.Errorf("%v\n"+
					"expectedHasLeadingAndTrailingParenSigns = %v\n"+
					"gotHasLeadingAndTrailingParenSigns = %v\n",
					tt.baseStr, expectedHasLeadingAndTrailingParenSigns, actualHasLeadingAndTrailingParenSigns)
			}

		})

	}

}
