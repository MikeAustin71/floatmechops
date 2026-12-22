package floatmech

const (
	// maxDecimalSeparatorRunes caps the length (in runes) of the
	// decimal separator rune slice stored on a NumStrFracDto object.
	// Both the SetDecimalSeparatorStr()/SetDecimalSeparatorRunes()
	// setters and the SetPureFracDigits() parse path enforce this
	// bound so all entry points share the same policy.
	maxDecimalSeparatorRunes = 5

	// maxThousandsSeparatorRunes caps the length (in runes) of the
	// thousands separator rune slice stored on a NumStrIntDto object.
	// The numStrIntDtoUtil040.setThousandsSeparatorRunes() setter
	// enforces this bound.
	maxThousandsSeparatorRunes = 5
)
