package floatmech

import "testing"

func TestNumericSignType_String(t *testing.T) {
	tests := []struct {
		name  string
		value NumericSignType
		want  string
	}{
		{
			name:  "NegativeValue",
			value: NegativeSignValue,
			want:  "Negative",
		},
		{
			name:  "PositiveValue",
			value: PositiveSignValue,
			want:  "Positive",
		},
		{
			name:  "invalid_value_less_than_negative",
			value: -2,
			want:  "None - INVALID",
		},
		{
			name:  "invalid_value_greater_than_positive",
			value: 3,
			want:  "None - INVALID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nst := tt.value
			got := nst.String()
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNumericSignType_IsNegative(t *testing.T) {
	tests := []struct {
		name  string
		value NumericSignType
		want  bool
	}{
		{
			name:  "NegativeValue",
			value: NegativeSignValue,
			want:  true,
		},
		{
			name:  "PositiveValue",
			value: PositiveSignValue,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nst := tt.value
			if got := nst.IsNegative(); got != tt.want {
				t.Errorf("IsNegative() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNumericSignType_IsPositive(t *testing.T) {
	tests := []struct {
		name  string
		value NumericSignType
		want  bool
	}{
		{
			name:  "NegativeValue",
			value: NegativeSignValue,
			want:  false,
		},
		{
			name:  "PositiveValue",
			value: PositiveSignValue,
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nst := tt.value
			if got := nst.IsPositive(); got != tt.want {
				t.Errorf("IsPositive() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNumericSignType_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		value NumericSignType
		want  bool
	}{
		{
			name:  "NegativeValue",
			value: NegativeSignValue,
			want:  true,
		},
		{
			name:  "PositiveValue",
			value: PositiveSignValue,
			want:  true,
		},
		{
			name:  "invalid_value_less_than_negative",
			value: -2,
			want:  false,
		},
		{
			name:  "invalid_value_greater_than_positive",
			value: 3,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nst := tt.value
			if got := nst.IsValidNoError(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNumericSignType_SetPositive(t *testing.T) {
	nst := NegativeSignValue
	nst.SetPositive()
	if nst != PositiveSignValue {
		t.Errorf("after SetPositive() = %v, want %v", nst, PositiveSignValue)
	}
}

func TestNumericSignTypeNames(t *testing.T) {
	want := [...]string{"Invalid Numeric Sign Type", "Negative", "Positive"}
	if len(NumericSignTypeNames) != len(want) {
		t.Fatalf("len(NumericSignTypeNames) = %d, want %d", len(NumericSignTypeNames), len(want))
	}
	for i := range want {
		if NumericSignTypeNames[i] != want[i] {
			t.Errorf("NumericSignTypeNames[%d] = %q, want %q", i, NumericSignTypeNames[i], want[i])
		}
	}
}
