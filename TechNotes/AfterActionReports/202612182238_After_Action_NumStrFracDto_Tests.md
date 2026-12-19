# After Action Report - NumStrFracDto Method Tests

- **Date:** 2026-12-18 22:38 (local timestamp per file name)
- **Report Date:** 2026-12-18
- **Author:** Kilo (AI Assistant)
- **Scope:** Test authoring for `NumStrFracDto` methods
  - `CloneOnError()` — 8 test scenarios
  - `GetFracDecimalSeparatorRunes()` — 8 test scenarios
  - `GetFracDecimalSeparatorStr()` — 8 test scenarios
  - `GetNumericSignType()` — 10 test scenarios
- **Test File Created:** `floatmech/zzzt_numStrFracDto_0003000_test.go`
- **Source Under Test:** `floatmech/numStrFracDto_0001000.go`

---

## Problems Encountered

1. **Validation-gated test setups caused 3 initial test failures.**
   Three test scenarios (`GetFracDecimalSeparatorRunes_00030`,
   `GetFracDecimalSeparatorRunes_00050`, and
   `GetFracDecimalSeparatorStr_00030`) initially failed with:

   ```
   Error Message: Error: NumStrFracDto object nsFracDto is invalid.
   Re-initialize this NumStrFracDto object.
   ```

   These setups populated only the decimal separator via
   `SetDecimalSeparatorStr()` on an object created by
   `new(NumStrFracDto)` without ever parsing frac digits. Because
   the validator (`numStrFracDtoUtil020.isValidOnErrorNumStrFracDto`
   in `floatmech/numStrFracDto_0002000.go`, line 62) rejects any
   object whose `isValid` flag is `false`, the getter methods could
   not pass validation to reach the member value they were meant to
   return.

---

## Errors Identified

| # | Error | Location | Root Cause |
|---|-------|----------|-----------|
| 1 | `GetFracDecimalSeparatorRunes()` returned validation error in 2 tests | `zzzt_numStrFracDto_0003000_test.go` (`_00030`, `_00050`) | Object never made valid; `SetDecimalSeparatorStr()` does not validate/populate the full object state. |
| 2 | `GetFracDecimalSeparatorStr()` returned validation error in 1 test | `zzzt_numStrFracDto_0003000_test.go` (`_00030`) | Same root cause as errors 1. |

---

## Corrective Action Taken

- Changed the failing test setups to use `SetPureFracDigits("123", ".;")`,
  which parses frac digits, sets all internal state flags, validates the
  object, and therefore allows subsequent getter calls to succeed. This
  matches the setup pattern already used throughout
  `floatmech/zzzt_numStrFracDto_0002000_test.go`.
- Re-ran the full verification chain; all tests now pass.

### Verification Results

| Check | Result |
|-------|--------|
| `gofmt -l .` | Zero files reported |
| `go vet ./...` | No issues |
| `go test ./... -count=1` | All packages pass (`ok github.com/MikeAustin71/floatmechops/floatmech`) |

---

## Recommendations for Improvement

1. **Clarify (or enforce) validation semantics of separator setters.**
   — **RESOLVED (Eager Validation Strategy Implemented).**
   The shared internal util method
   `numStrFracDtoUtil040.setDecimalSeparatorRunes()` now performs full
   object validation via
   `numStrFracDtoUtil020.isValidOnErrorNumStrFracDto()` immediately
   after storing the separator rune slice, wrapping any validation
   failure with `GetErrorFromFunctionCall` before returning. Because
   both public setters — `SetDecimalSeparatorStr()` and
   `SetDecimalSeparatorRunes()` — delegate to this single util method,
   one change enforces the policy for both entry points. Setting a
   valid separator on a zero-valued/invalid object now returns an
   error immediately rather than leaving the object invalid until the
   next getter call.

   **Source Code Files Modified:**
   - `floatmech/numStrFracDto_0004000.go` — eager validation added
     to `numStrFracDtoUtil040.setDecimalSeparatorRunes()`;
     `fmt` import added for the shared-constant error message.

2. **Fix copy-paste error label in `GetFracDecimalSeparatorStr()`.**
   — **RESOLVED.**
   The error configuration in
   `floatmech/numStrFracDto_0001000.go` now names `thisFunction` as
   `"GetFracDecimalSeparatorStr()"`, matching the method it configures.

   **Source Code Files Modified:**
   - `floatmech/numStrFracDto_0001000.go` — corrected
     `thisFunction` label in `GetFracDecimalSeparatorStr()`.

3. **Reconcile inconsistent separator length bounds.**
   — **RESOLVED.**
   A package constant `maxDecimalSeparatorRunes = 5` was introduced and
   is enforced by both entry points:
   `numStrFracDtoUtil040.setDecimalSeparatorRunes()` (backing both
   public separator setters) and `numStrFracDtoUtil070
   .setPureFracDigits()` (the `SetPureFracDigits()` parse path). The
   check in `setPureFracDigits()` converts the incoming string to a
   rune slice before comparing length, so the bound is applied to rune
   length, not byte length — string length and rune-array length may
   differ for multi-byte separators.

   **Source Code Files Modified:**
   - `floatmech/numStrMathConstants_0001000.go` — new file; defines
     package constant `maxDecimalSeparatorRunes = 5` (intended for use
     by other number string types).
   - `floatmech/numStrFracDto_0007000.go` — rune-length bound
     enforced on `decimalSeparatorStr` in
     `setPureFracDigits()`; `fmt` import added.
   - `floatmech/numStrFracDto_0004000.go` — hardcoded `5` replaced
     with `maxDecimalSeparatorRunes`; `fmt` import added.

### Post-Resolution Verification (All Recommendations)

| Check | Result |
|-------|--------|
| `gofmt -l .` | Zero files reported |
| `go vet ./...` | No issues |
| `go test ./... -count=1` | All packages pass (`ok github.com/MikeAustin71/floatmechops/floatmech`) |