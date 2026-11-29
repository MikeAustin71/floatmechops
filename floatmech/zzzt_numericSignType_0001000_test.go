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
			value: NegativeValue,
			want:  "Negative",
		},
		{
			name:  "PositiveValue",
			value: PositiveValue,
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
			value: NegativeValue,
			want:  true,
		},
		{
			name:  "PositiveValue",
			value: PositiveValue,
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
			value: NegativeValue,
			want:  false,
		},
		{
			name:  "PositiveValue",
			value: PositiveValue,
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

func TestNumericSignType_IsNegativeOrZero(t *testing.T) {
	tests := []struct {
		name  string
		value NumericSignType
		want  bool
	}{
		{
			name:  "NegativeValue",
			value: NegativeValue,
			want:  true,
		},
		{
			name:  "PositiveValue",
			value: PositiveValue,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nst := tt.value
			if got := nst.IsNegativeOrZero(); got != tt.want {
				t.Errorf("IsNegativeOrZero() = %v, want %v", got, tt.want)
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
			value: NegativeValue,
			want:  true,
		},
		{
			name:  "PositiveValue",
			value: PositiveValue,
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
			if got := nst.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNumericSignType_SetPositive(t *testing.T) {
	nst := NegativeValue
	nst.SetPositive()
	if nst != PositiveValue {
		t.Errorf("after SetPositive() = %v, want %v", nst, PositiveValue)
	}
}

func TestNumericSignTypeNames(t *testing.T) {
	want := [...]string{"Invalid Sign", "Negative", "Positive"}
	if len(NumericSignTypeNames) != len(want) {
		t.Fatalf("len(NumericSignTypeNames) = %d, want %d", len(NumericSignTypeNames), len(want))
	}
	for i := range want {
		if NumericSignTypeNames[i] != want[i] {
			t.Errorf("NumericSignTypeNames[%d] = %q, want %q", i, NumericSignTypeNames[i], want[i])
		}
	}
}
