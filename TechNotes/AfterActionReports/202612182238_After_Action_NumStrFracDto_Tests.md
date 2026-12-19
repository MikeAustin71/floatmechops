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
   `SetDecimalSeparatorStr()` and `SetDecimalSeparatorRunes()` mutate
   state without validating the object. Callers (and tests) can easily
   assume a successful set implies a valid object. Either document that
   validation only occurs on the next getter call, or validate eagerly
   within the setters.

2. **Fix copy-paste error label in `GetFracDecimalSeparatorStr()`.**
   The error configuration in
   `floatmech/numStrFracDto_0001000.go` (line 716) names
   `thisFunction` as `"GetFracDecimalSeparatorRunes()"`, which
   mislabels error output for callers diagnosing failures.

3. **Reconcile inconsistent separator length bounds.**
   `SetDecimalSeparatorStr()` / `SetDecimalSeparatorRunes()` enforce a
   maximum of 5 runes (via `numStrFracDtoUtil040`), while
   `SetPureFracDigits()` accepts any-length decimal separator strings.
   The two entry points should share the same bounds policy.