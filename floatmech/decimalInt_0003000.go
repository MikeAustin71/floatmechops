package floatmech

type decimalIntUtil030 struct{}

func (decIntUtil030 *decimalIntUtil030) newEmptyDecimalInt() *DecimalInt {

	newDecInt := new(DecimalInt)

	_ = new(decimalIntUtil050).setDecIntInvalid(newDecInt)

	return newDecInt
}
