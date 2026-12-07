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

func TestNumericValueType_String_00020(t *testing.T) {
	var nvt *NumericValueType
	if got := nvt.String(); got != "INVALID" {
		t.Errorf("nil receiver String() = %q, want %q", got, "INVALID")
		return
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

func TestNumericValueType_IsInteger_00020(t *testing.T) {
	var nvt *NumericValueType
	if got := nvt.IsInteger(); got != false {
		t.Errorf("nil receiver IsInteger() = %v, want %v", got, false)
		return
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

func TestNumericValueType_IsFloatingPoint_00020(t *testing.T) {
	var nvt *NumericValueType
	if got := nvt.IsFloatingPoint(); got != false {
		t.Errorf("nil receiver IsFloatingPoint() = %v, want %v", got, false)
		return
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

func TestNumericValueType_IsFractionPartValue_00020(t *testing.T) {
	var nvt *NumericValueType
	if got := nvt.IsFractionPartValue(); got != false {
		t.Errorf("nil receiver IsFractionPartValue() = %v, want %v", got, false)
		return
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

func TestNumericValueType_IsValid_00020(t *testing.T) {
	var nvt *NumericValueType
	if got := nvt.IsValid(); got != false {
		t.Errorf("nil receiver IsValid() = %v, want %v", got, false)
		return
	}
}

func TestNumericValueType_IsNotValid(t *testing.T) {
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
			want:  true,
		},
		{
			name:  "invalid_value_greater_than_max",
			value: 5,
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			if got := nvt.IsNotValid(); got != tt.want {
				t.Errorf("IsNotValid() = %v, want %v", got, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_IsNotValid_00020(t *testing.T) {
	var nvt *NumericValueType
	if got := nvt.IsNotValid(); got != true {
		t.Errorf("nil receiver IsNotValid() = %v, want %v", got, true)
		return
	}
}

func TestNumericValueType_IsScientificNotation(t *testing.T) {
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
			want:  false,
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			if got := nvt.IsScientificNotation(); got != tt.want {
				t.Errorf("IsScientificNotation() = %v, want %v", got, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_IsScientificNotation_00020(t *testing.T) {
	var nvt *NumericValueType
	if got := nvt.IsScientificNotation(); got != false {
		t.Errorf("nil receiver IsScientificNotation() = %v, want %v", got, false)
		return
	}
}

func TestNumericValueType_SetInteger(t *testing.T) {
	tests := []struct {
		name     string
		starting NumericValueType
		want     NumericValueType
	}{
		{
			name:     "from_FloatingPointValue",
			starting: FloatingPointValue,
			want:     IntegerValue,
		},
		{
			name:     "from_FractionPartValue",
			starting: FractionPartValue,
			want:     IntegerValue,
		},
		{
			name:     "from_ScientificNotationValue",
			starting: ScientificNotationValue,
			want:     IntegerValue,
		},
		{
			name:     "from_NotValidNumValueType",
			starting: NotValidNumValueType,
			want:     IntegerValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.starting
			nvt.SetInteger()
			if nvt != tt.want {
				t.Errorf("after SetInteger() = %v, want %v", nvt, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_SetInteger_00020(t *testing.T) {
	var nvt *NumericValueType
	nvt.SetInteger()
}

func TestNumericValueType_SetFloatingPoint(t *testing.T) {
	tests := []struct {
		name     string
		starting NumericValueType
		want     NumericValueType
	}{
		{
			name:     "from_IntegerValue",
			starting: IntegerValue,
			want:     FloatingPointValue,
		},
		{
			name:     "from_FractionPartValue",
			starting: FractionPartValue,
			want:     FloatingPointValue,
		},
		{
			name:     "from_ScientificNotationValue",
			starting: ScientificNotationValue,
			want:     FloatingPointValue,
		},
		{
			name:     "from_NotValidNumValueType",
			starting: NotValidNumValueType,
			want:     FloatingPointValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.starting
			nvt.SetFloatingPoint()
			if nvt != tt.want {
				t.Errorf("after SetFloatingPoint() = %v, want %v", nvt, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_SetFloatingPoint_00020(t *testing.T) {
	var nvt *NumericValueType
	nvt.SetFloatingPoint()
}

func TestNumericValueType_SetFractionPart(t *testing.T) {
	tests := []struct {
		name     string
		starting NumericValueType
		want     NumericValueType
	}{
		{
			name:     "from_IntegerValue",
			starting: IntegerValue,
			want:     FractionPartValue,
		},
		{
			name:     "from_FloatingPointValue",
			starting: FloatingPointValue,
			want:     FractionPartValue,
		},
		{
			name:     "from_ScientificNotationValue",
			starting: ScientificNotationValue,
			want:     FractionPartValue,
		},
		{
			name:     "from_NotValidNumValueType",
			starting: NotValidNumValueType,
			want:     FractionPartValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.starting
			nvt.SetFractionPart()
			if nvt != tt.want {
				t.Errorf("after SetFractionPart() = %v, want %v", nvt, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_SetFractionPart_00020(t *testing.T) {
	var nvt *NumericValueType
	nvt.SetFractionPart()
}

func TestNumericValueType_SetInvalid(t *testing.T) {
	tests := []struct {
		name     string
		starting NumericValueType
		want     NumericValueType
	}{
		{
			name:     "from_IntegerValue",
			starting: IntegerValue,
			want:     NotValidNumValueType,
		},
		{
			name:     "from_FloatingPointValue",
			starting: FloatingPointValue,
			want:     NotValidNumValueType,
		},
		{
			name:     "from_FractionPartValue",
			starting: FractionPartValue,
			want:     NotValidNumValueType,
		},
		{
			name:     "from_ScientificNotationValue",
			starting: ScientificNotationValue,
			want:     NotValidNumValueType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.starting
			nvt.SetInvalid()
			if nvt != tt.want {
				t.Errorf("after SetInvalid() = %v, want %v", nvt, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_SetInvalid_00020(t *testing.T) {
	var nvt *NumericValueType
	nvt.SetInvalid()
}

func TestNumericValueType_SetScientificNotation(t *testing.T) {
	tests := []struct {
		name     string
		starting NumericValueType
		want     NumericValueType
	}{
		{
			name:     "from_IntegerValue",
			starting: IntegerValue,
			want:     ScientificNotationValue,
		},
		{
			name:     "from_FloatingPointValue",
			starting: FloatingPointValue,
			want:     ScientificNotationValue,
		},
		{
			name:     "from_FractionPartValue",
			starting: FractionPartValue,
			want:     ScientificNotationValue,
		},
		{
			name:     "from_NotValidNumValueType",
			starting: NotValidNumValueType,
			want:     ScientificNotationValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.starting
			nvt.SetScientificNotation()
			if nvt != tt.want {
				t.Errorf("after SetScientificNotation() = %v, want %v", nvt, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_SetScientificNotation_00020(t *testing.T) {
	var nvt *NumericValueType
	nvt.SetScientificNotation()
}

func TestNumericValueType_Clone(t *testing.T) {
	tests := []struct {
		name  string
		value NumericValueType
	}{
		{
			name:  "IntegerValue",
			value: IntegerValue,
		},
		{
			name:  "FloatingPointValue",
			value: FloatingPointValue,
		},
		{
			name:  "FractionPartValue",
			value: FractionPartValue,
		},
		{
			name:  "ScientificNotationValue",
			value: ScientificNotationValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			clone := nvt.Clone()
			if clone == nil {
				t.Errorf("Clone() returned nil")
				return
			}
			if *clone != nvt {
				t.Errorf("Clone() = %v, want %v", *clone, nvt)
				return
			}
			if clone == &nvt {
				t.Errorf("Clone() returned the same pointer as the receiver")
				return
			}
		})
	}
}

func TestNumericValueType_Clone_00020(t *testing.T) {
	var nvt *NumericValueType
	clone := nvt.Clone()
	if clone == nil {
		t.Errorf("nil receiver Clone() returned nil")
		return
	}
	if *clone != NotValidNumValueType {
		t.Errorf("nil receiver Clone() = %v, want %v", *clone, NotValidNumValueType)
		return
	}
}

func TestNumericValueType_CopyIn(t *testing.T) {
	tests := []struct {
		name   string
		source NumericValueType
	}{
		{
			name:   "IntegerValue",
			source: IntegerValue,
		},
		{
			name:   "FloatingPointValue",
			source: FloatingPointValue,
		},
		{
			name:   "FractionPartValue",
			source: FractionPartValue,
		},
		{
			name:   "ScientificNotationValue",
			source: ScientificNotationValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := tt.source
			dest := NotValidNumValueType
			if err := dest.CopyIn(&source); err != nil {
				t.Errorf("CopyIn() unexpected error: %v", err)
				return
			}
			if dest != tt.source {
				t.Errorf("after CopyIn() = %v, want %v", dest, tt.source)
				return
			}
		})
	}
}

func TestNumericValueType_CopyIn_00020(t *testing.T) {
	var nvt *NumericValueType
	source := IntegerValue
	if err := nvt.CopyIn(&source); err == nil {
		t.Errorf("nil receiver CopyIn() expected error, got nil")
		return
	}
}

func TestNumericValueType_CopyOut(t *testing.T) {
	tests := []struct {
		name  string
		value NumericValueType
	}{
		{
			name:  "IntegerValue",
			value: IntegerValue,
		},
		{
			name:  "FloatingPointValue",
			value: FloatingPointValue,
		},
		{
			name:  "FractionPartValue",
			value: FractionPartValue,
		},
		{
			name:  "ScientificNotationValue",
			value: ScientificNotationValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.value
			dest := NotValidNumValueType
			if err := nvt.CopyOut(&dest); err != nil {
				t.Errorf("CopyOut() unexpected error: %v", err)
				return
			}
			if dest != nvt {
				t.Errorf("after CopyOut() = %v, want %v", dest, nvt)
				return
			}
		})
	}
}

func TestNumericValueType_CopyOut_00020(t *testing.T) {
	var nvt *NumericValueType
	dest := NotValidNumValueType
	if err := nvt.CopyOut(&dest); err == nil {
		t.Errorf("nil receiver CopyOut() expected error, got nil")
		return
	}
}

func TestNumericValueType_NewNumericValueType(t *testing.T) {
	tests := []struct {
		name     string
		receiver NumericValueType
		want     NumericValueType
	}{
		{
			name:     "from_IntegerValue",
			receiver: IntegerValue,
			want:     NotValidNumValueType,
		},
		{
			name:     "from_FloatingPointValue",
			receiver: FloatingPointValue,
			want:     NotValidNumValueType,
		},
		{
			name:     "from_FractionPartValue",
			receiver: FractionPartValue,
			want:     NotValidNumValueType,
		},
		{
			name:     "from_ScientificNotationValue",
			receiver: ScientificNotationValue,
			want:     NotValidNumValueType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nvt := tt.receiver
			result := nvt.NewNumericValueType()
			if result == nil {
				t.Errorf("NewNumericValueType() returned nil")
				return
			}
			if *result != tt.want {
				t.Errorf("NewNumericValueType() = %v, want %v", *result, tt.want)
				return
			}
		})
	}
}

func TestNumericValueType_NewNumericValueType_00020(t *testing.T) {
	var nvt *NumericValueType
	result := nvt.NewNumericValueType()
	if result == nil {
		t.Errorf("nil receiver NewNumericValueType() returned nil")
		return
	}
	if *result != NotValidNumValueType {
		t.Errorf("nil receiver NewNumericValueType() = %v, want %v", *result, NotValidNumValueType)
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
