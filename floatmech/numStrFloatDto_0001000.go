package floatmech

type NumStrFloatDto struct {
	FractionalRunes     []rune
	DecimalSeparator    []rune
	NumType             NumericValueType
	NumIntegerDigits    uint
	IntegerRunes        []rune
	NumFractionalDigits uint
	NumericSign         NumericSignType
	ValueIsZero         bool
	ValueIsOne          bool
}
