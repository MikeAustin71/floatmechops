package floatmech

import "testing"

func TestNumericValueType_String(t *testing.T) {
	tests := []struct {
		name  string
		value NumericValueType
		want  string
	}{
		{
			name:  "IntegerValue",
			value: IntegerValue,
			want:  "IntegerValue",
		},
		{
			name:  "FloatingPointValue",
			value: FloatingPointValue,
			want:  "FloatingPointValue",
		},
		{
			name:  "FractionPartValue",
			value: FractionPartValue,
			want:  "FractionPartValue",
		},
		{
			name:  "ScientificNotationValue",
			value: ScientificNotationValue,
			want:  "ScientificNotation",
		},
		{
			name:  "invalid_zero_value",
			value: 0,
			want:  "INVALID",
		},
		{
			name:  "invalid_value_greater_than_max",
			value: 5,
			want:  "INVALID",
		},
		{
			name:  "invalid_negative_value",
			value: -1,
			want:  "INVALID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			got := nvt.String()
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_IsInteger(t *testing.T) {
	tests := []struct {
		name  string
		value NumericValueType
		want  bool
	}{
		{
			name:  "IntegerValue",
			value: IntegerValue,
			want:  true,
		},
		{
			name:  "FloatingPointValue",
			value: FloatingPointValue,
			want:  false,
		},
		{
			name:  "FractionPartValue",
			value: FractionPartValue,
			want:  false,
		},
		{
			name:  "ScientificNotationValue",
			value: ScientificNotationValue,
			want:  false,
		},
		{
			name:  "invalid_zero_value",
			value: 0,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			if got := nvt.IsInteger(); got != tt.want {
				t.Errorf("IsInteger() = %v, want %v", got, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_IsFloatingPoint(t *testing.T) {
	tests := []struct {
		name  string
		value NumericValueType
		want  bool
	}{
		{
			name:  "IntegerValue",
			value: IntegerValue,
			want:  false,
		},
		{
			name:  "FloatingPointValue",
			value: FloatingPointValue,
			want:  true,
		},
		{
			name:  "FractionPartValue",
			value: FractionPartValue,
			want:  false,
		},
		{
			name:  "ScientificNotationValue",
			value: ScientificNotationValue,
			want:  false,
		},
		{
			name:  "invalid_zero_value",
			value: 0,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			if got := nvt.IsFloatingPoint(); got != tt.want {
				t.Errorf("IsFloatingPoint() = %v, want %v", got, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_IsFractionPartValue(t *testing.T) {
	tests := []struct {
		name  string
		value NumericValueType
		want  bool
	}{
		{
			name:  "IntegerValue",
			value: IntegerValue,
			want:  false,
		},
		{
			name:  "FloatingPointValue",
			value: FloatingPointValue,
			want:  false,
		},
		{
			name:  "FractionPartValue",
			value: FractionPartValue,
			want:  true,
		},
		{
			name:  "ScientificNotationValue",
			value: ScientificNotationValue,
			want:  false,
		},
		{
			name:  "invalid_zero_value",
			value: 0,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			if got := nvt.IsFractionPartValue(); got != tt.want {
				t.Errorf("IsFractionPartValue() = %v, want %v", got, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		value NumericValueType
		want  bool
	}{
		{
			name:  "IntegerValue",
			value: IntegerValue,
			want:  true,
		},
		{
			name:  "FloatingPointValue",
			value: FloatingPointValue,
			want:  true,
		},
		{
			name:  "FractionPartValue",
			value: FractionPartValue,
			want:  true,
		},
		{
			name:  "ScientificNotationValue",
			value: ScientificNotationValue,
			want:  true,
		},
		{
			name:  "invalid_zero_value",
			value: 0,
			want:  false,
		},
		{
			name:  "invalid_value_greater_than_max",
			value: 5,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			if got := nvt.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_SetInteger(t *testing.T) {
	nvt := FloatingPointValue
	nvt.SetInteger()
	if nvt != IntegerValue {
		t.Errorf("after SetInteger() = %v, want %v", nvt, IntegerValue)
		return
	}
}

func TestNumericValueType_SetFloatingPoint(t *testing.T) {
	nvt := IntegerValue
	nvt.SetFloatingPoint()
	if nvt != FloatingPointValue {
		t.Errorf("after SetFloatingPoint() = %v, want %v", nvt, FloatingPointValue)
		return
	}
}

func TestNumericValueType_SetFractionPart(t *testing.T) {
	nvt := IntegerValue
	nvt.SetFractionPart()
	if nvt != FractionPartValue {
		t.Errorf("after SetFractionPart() = %v, want %v", nvt, FractionPartValue)
		return
	}
}

func TestNumericValueType_Values(t *testing.T) {
	if IntegerValue != 1 {
		t.Errorf("IntegerValue = %d, want 1", int(IntegerValue))
		return
	}
	if FloatingPointValue != 2 {
		t.Errorf("FloatingPointValue = %d, want 2", int(FloatingPointValue))
		return
	}
	if FractionPartValue != 3 {
		t.Errorf("FractionPartValue = %d, want 3", int(FractionPartValue))
		return
	}
	if ScientificNotationValue != 4 {
		t.Errorf("ScientificNotationValue = %d, want 4", int(ScientificNotationValue))
		return
	}
}

func TestNumericValueTypeNames(t *testing.T) {
	want := [...]string{
		"INVALID",
		"IntegerValue",
		"FloatingPointValue",
		"FractionPartValue",
		"ScientificNotation",
	}
	if len(NumericValueTypeNames) != len(want) {
		t.Fatalf("len(NumericValueTypeNames) = %d, want %d", len(NumericValueTypeNames), len(want))
	}
	for i := range want {
		if NumericValueTypeNames[i] != want[i] {
			t.Errorf("NumericValueTypeNames[%d] = %q, want %q", i, NumericValueTypeNames[i], want[i])
			return
		}
	}
}
