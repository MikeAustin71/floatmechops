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

	if !host.IsValidNoError() {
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

	if host.IsValidNoError() {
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

	if host.IsValidNoError() {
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

func TestDecimalFloat_CloneOnError_00010(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("62.7957", 8, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	clone, err := src.CloneOnError()
	if err != nil {
		t.Errorf("src.Clone() failed: %s", err.Error())

		return
	}

	if !clone.IsValidNoError() {
		t.Errorf("src.Clone() returned an invalid DecimalFloat (val is nil)")

		return
	}

	if clone.String() != src.String() {
		t.Errorf("\n"+
			"Expected Clone Value: %s\n"+
			"  Actual Clone Value: %s\n",
			src.String(), clone.String())

		return
	}

	if clone.prec != src.prec {
		t.Errorf("\n"+
			"Expected prec: %d\n"+
			"  Actual prec: %d\n",
			src.prec, clone.prec)

		return
	}

	if clone.mode != src.mode {
		t.Errorf("\n"+
			"Expected mode: %d\n"+
			"  Actual mode: %d\n",
			src.mode, clone.mode)

		return
	}

	if clone.targetFractionalDigits != src.targetFractionalDigits {
		t.Errorf("\n"+
			"Expected targetFractionalDigits: %d\n"+
			"  Actual targetFractionalDigits: %d\n",
			src.targetFractionalDigits, clone.targetFractionalDigits)

		return
	}

	return
}

func TestDecimalFloat_CloneOnError_00020(t *testing.T) {

	var src *DecimalFloat

	clone, err := src.CloneOnError()

	if err == nil {
		t.Errorf("(*DecimalFloat)(nil).Clone() returned a nil error; expected non-nil")

		return
	}

	if clone == nil {
		t.Errorf("(*DecimalFloat)(nil).Clone() returned a nil *DecimalFloat; expected non-nil")

		return
	}

	if clone.IsValidNoError() {
		t.Errorf("(*DecimalFloat)(nil).Clone() returned a valid DecimalFloat; expected invalid (val == nil)")

		return
	}

	return
}

func TestDecimalFloat_CloneOnError_00030(t *testing.T) {

	invalidSource := &DecimalFloat{}

	clone, err := invalidSource.CloneOnError()

	if err == nil {
		t.Errorf("(*DecimalFloat)(val==nil).Clone() returned a nil error; expected non-nil")

		return
	}

	if clone == nil {
		t.Errorf("(*DecimalFloat)(val==nil).Clone() returned a nil *DecimalFloat; expected non-nil")

		return
	}

	if clone.IsValidNoError() {
		t.Errorf("(*DecimalFloat)(val==nil).Clone() returned a valid DecimalFloat; expected invalid (val == nil)")

		return
	}

	return
}

func TestDecimalFloat_CloneOnError_00040(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("62.7957", 8, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	clone, err := src.CloneOnError()
	if err != nil {
		t.Errorf("src.Clone() failed: %s", err.Error())

		return
	}

	if clone == src {
		t.Errorf("src.Clone() returned the same pointer as src; expected a new object")

		return
	}

	if clone.val == src.val {
		t.Errorf("clone.val and src.val share the same *big.Float pointer; expected an independent copy")

		return
	}

	// Mutating the source after Clone must not affect the clone.
	src.val.Neg(src.val)

	expectedCloneValue := "62.79570000"

	if clone.String() != expectedCloneValue {
		t.Errorf("\n"+
			"Expected Clone Value (after src mutation): %s\n"+
			"  Actual Clone Value (after src mutation): %s\n",
			expectedCloneValue, clone.String())

		return
	}

	// Mutating the clone after Clone must not affect the source.
	clone.val.Neg(clone.val)

	expectedSourceValue := "-62.79570000"

	if src.String() != expectedSourceValue {
		t.Errorf("\n"+
			"Expected Source Value (after clone mutation): %s\n"+
			"  Actual Source Value (after clone mutation): %s\n",
			expectedSourceValue, src.String())

		return
	}

	return
}

func TestDecimalFloat_CloneOnError_00050(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("-1234.56789", 8, big.ToNearestEven)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	clone, err := src.CloneOnError()
	if err != nil {
		t.Errorf("src.Clone() failed: %s", err.Error())

		return
	}

	if clone.String() != src.String() {
		t.Errorf("\n"+
			"Expected Clone Value: %s\n"+
			"  Actual Clone Value: %s\n",
			src.String(), clone.String())

		return
	}

	if clone.prec != src.prec {
		t.Errorf("\n"+
			"Expected prec: %d\n"+
			"  Actual prec: %d\n",
			src.prec, clone.prec)

		return
	}

	if clone.mode != src.mode {
		t.Errorf("\n"+
			"Expected mode: %d\n"+
			"  Actual mode: %d\n",
			src.mode, clone.mode)

		return
	}

	if clone.targetFractionalDigits != src.targetFractionalDigits {
		t.Errorf("\n"+
			"Expected targetFractionalDigits: %d\n"+
			"  Actual targetFractionalDigits: %d\n",
			src.targetFractionalDigits, clone.targetFractionalDigits)

		return
	}

	return
}

func TestDecimalFloat_CloneOnError_00060(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("0.00000001", 8, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	clone, err := src.CloneOnError()
	if err != nil {
		t.Errorf("src.Clone() failed: %s", err.Error())

		return
	}

	if !clone.IsValidNoError() {
		t.Errorf("src.Clone() returned an invalid DecimalFloat (val is nil)")

		return
	}

	if clone.String() != src.String() {
		t.Errorf("\n"+
			"Expected Clone Value: %s\n"+
			"  Actual Clone Value: %s\n",
			src.String(), clone.String())

		return
	}

	return
}

func TestDecimalFloat_CloneOnError_00070(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("7.25", 4, big.ToNearestAway)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	clone1, err := src.CloneOnError()
	if err != nil {
		t.Errorf("src.Clone() (1st) failed: %s", err.Error())

		return
	}

	clone2, err := src.CloneOnError()
	if err != nil {
		t.Errorf("src.Clone() (2nd) failed: %s", err.Error())

		return
	}

	if clone1 == clone2 {
		t.Errorf("Two consecutive src.Clone() calls returned the same pointer; expected independent objects")

		return
	}

	if clone1.val == clone2.val {
		t.Errorf("Two consecutive src.Clone() calls share the same *big.Float pointer; expected independent copies")

		return
	}

	if clone1.String() != clone2.String() {
		t.Errorf("\n"+
			"Expected 1st Clone Value: %s\n"+
			"  Actual 2nd Clone Value: %s\n",
			clone1.String(), clone2.String())

		return
	}

	// Both clones must remain independent of the source.
	src.val.Neg(src.val)

	if clone1.String() != "7.2500" || clone2.String() != "7.2500" {
		t.Errorf("\n"+
			"Expected Clone Values (after src mutation): '7.2500'\n"+
			"  Actual 1st Clone Value: %s\n"+
			"  Actual 2nd Clone Value: %s\n",
			clone1.String(), clone2.String())

		return
	}

	return
}

func TestDecimalFloat_CloneOnError_00080(t *testing.T) {

	src, err := new(DecimalFloat).NewFromFloatNumStr("99.99999999", 8, big.ToNearestEven)
	if err != nil {
		t.Errorf("NewFromFloatNumStr() failed: %s", err.Error())

		return
	}

	clone, err := src.CloneOnError()
	if err != nil {
		t.Errorf("src.Clone() failed: %s", err.Error())

		return
	}

	// The clone preserves the source's rounding mode.
	if clone.mode != big.ToNearestEven {
		t.Errorf("\n"+
			"Expected mode: ToNearestEven (%d)\n"+
			"  Actual mode: %d\n",
			big.ToNearestEven, clone.mode)

		return
	}

	if clone.mode != src.mode {
		t.Errorf("\n"+
			"Expected mode: %d\n"+
			"  Actual mode: %d\n",
			src.mode, clone.mode)

		return
	}

	if clone.String() != src.String() {
		t.Errorf("\n"+
			"Expected Clone Value: %s\n"+
			"  Actual Clone Value: %s\n",
			src.String(), clone.String())

		return
	}

	return
}
