package floatmech

const (
	// maxDecimalSeparatorRunes caps the length (in runes) of the
	// decimal separator rune slice stored on a NumStrFracDto object.
	// Both the SetDecimalSeparatorStr()/SetDecimalSeparatorRunes()
	// setters and the SetPureFracDigits() parse path enforce this
	// bound so all entry points share the same policy.
	maxDecimalSeparatorRunes = 5
)
