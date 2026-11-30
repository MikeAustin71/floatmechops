package floatmech

import (
	"math/big"
	"testing"
)

func TestDecimalFloat_CopyIn_00010(t *testing.T) {

	// Host starts as a zero-value object (val == nil).
	host := &DecimalFloat{}

	src, err := new(DecimalFloat).NewFromFloatNumStr("62.7957", 8, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	if err := host.CopyIn(src); err != nil {
		t.Errorf("host.CopyIn(src) failed: %s", err.Error())

		return
	}

	if !host.IsValid() {
		t.Errorf("host.CopyIn(src) left host invalid (val is nil)")

		return
	}

	if host.String() != src.String() {
		t.Errorf("\n"+
			"Expected Host Value: %s\n"+
			"  Actual Host Value: %s\n",
			src.String(), host.String())

		return
	}

	if host.prec != src.prec {
		t.Errorf("\n"+
			"Expected prec: %d\n"+
			"  Actual prec: %d\n",
			src.prec, host.prec)

		return
	}

	if host.mode != src.mode {
		t.Errorf("\n"+
			"Expected mode: %d\n"+
			"  Actual mode: %d\n",
			src.mode, host.mode)

		return
	}

	if host.targetFractionalDigits != src.targetFractionalDigits {
		t.Errorf("\n"+
			"Expected targetFractionalDigits: %d\n"+
			"  Actual targetFractionalDigits: %d\n",
			src.targetFractionalDigits, host.targetFractionalDigits)

		return
	}

	return
}

func TestDecimalFloat_CopyIn_00020(t *testing.T) {

	host := &DecimalFloat{}

	var nilSource *DecimalFloat

	err := host.CopyIn(nilSource)

	if err == nil {
		t.Errorf("host.CopyIn(nil source) returned a nil error; expected non-nil")

		return
	}

	if host.IsValid() {
		t.Errorf("host.CopyIn(nil source) left host valid; expected host unchanged (val == nil)")

		return
	}

	return
}

func TestDecimalFloat_CopyIn_00030(t *testing.T) {

	invalidSource := &DecimalFloat{}

	host := &DecimalFloat{}

	err := host.CopyIn(invalidSource)

	if err == nil {
		t.Errorf("host.CopyIn(source with nil val) returned a nil error; expected non-nil")

		return
	}

	if host.IsValid() {
		t.Errorf("host.CopyIn(source with nil val) left host valid; expected host unchanged (val == nil)")

		return
	}

	return
}

func TestDecimalFloat_CopyIn_00040(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("62.7957", 8, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	var host *DecimalFloat

	err = host.CopyIn(src)

	if err == nil {
		t.Errorf("(*DecimalFloat)(nil).CopyIn(src) returned a nil error; expected non-nil")

		return
	}

	return
}

func TestDecimalFloat_CopyIn_00050(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("62.7957", 8, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	host, err := new(DecimalFloat).NewFromFloatNumStr("0.0001", 4, big.ToNearestEven)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	err = host.CopyIn(src)
	if err != nil {
		t.Errorf("host.CopyIn(src) failed: %s", err.Error())

		return
	}

	if host.String() != src.String() {
		t.Errorf("\n"+
			"Expected Host Value: %s\n"+
			"  Actual Host Value: %s\n",
			src.String(), host.String())

		return
	}

	if host.prec != src.prec {
		t.Errorf("\n"+
			"Expected prec: %d\n"+
			"  Actual prec: %d\n",
			src.prec, host.prec)

		return
	}

	if host.mode != src.mode {
		t.Errorf("\n"+
			"Expected mode: %d\n"+
			"  Actual mode: %d\n",
			src.mode, host.mode)

		return
	}

	if host.targetFractionalDigits != src.targetFractionalDigits {
		t.Errorf("\n"+
			"Expected targetFractionalDigits: %d\n"+
			"  Actual targetFractionalDigits: %d\n",
			src.targetFractionalDigits, host.targetFractionalDigits)

		return
	}

	return
}

func TestDecimalFloat_CopyIn_00060(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("62.7957", 8, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	host := &DecimalFloat{}

	if err := host.CopyIn(src); err != nil {
		t.Errorf("host.CopyIn(src) failed: %s", err.Error())

		return
	}

	if host.val == src.val {
		t.Errorf("host.val and src.val share the same *big.Float pointer; expected an independent copy")

		return
	}

	// Mutating the source after CopyIn must not affect the host.
	src.val.Neg(src.val)

	expectedHostValue := "62.79570000"

	if host.String() != expectedHostValue {
		t.Errorf("\n"+
			"Expected Host Value (after src mutation): %s\n"+
			"  Actual Host Value (after src mutation): %s\n",
			expectedHostValue, host.String())

		return
	}

	return
}
