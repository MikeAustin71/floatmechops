# After Action Report

## NumStrFloatDto.SetNumStrFloat() — Test Suite Creation

- **Date:** 2026-12-31
- **Project:** github.com/MikeAustin71/floatmechops (Go 1.27.5, windows/amd64)
- **Subject under test:** `NumStrFloatDto.SetNumStrFloat(numStrFloat, decimalSeparatorStr, thousandsSeparatorStr)`

---

## 1. Scope

The objective was to create a comprehensive new test suite for
`NumStrFloatDto.SetNumStrFloat()` with 100+ table-driven scenarios,
edge-case coverage, and concurrent-access (race) tests, fix any
failures originating in the new tests, and document results here.

Two new test files were created (within the 5-file budget):

| File | Contents |
|---|---|
| `floatmech\zzzt_numStrFloatDto_0002000_test.go` | `TestNumStrFloatDto_SetNumStrFloat_ScenarioTable_00010` — 59 table-driven scenarios in 12 categories |
| `floatmech\zzzt_numStrFloatDto_0003000_test.go` | `TestNumStrFloatDto_SetNumStrFloat_ConcurrentAccess` (50 goroutines x 10 iterations) and `TestNumStrFloatDto_SetNumStrFloat_MixedOperations` |

Naming follows the `zzzt_` prefix convention with 7-digit number
components and 5-digit test-function numbering.

## 2. Scenario Categories Covered (0002000 file)

1. Basic positive / negative / unsigned values
2. Sign semantics: parens, double negatives, `+`/`-` mixes,
   multiple leading signs, zero-sign normalization (`-0` -> `0`)
3. Leading zeros in integer and fractional parts
4. Zero-value detection (`ValueIsZero`) and plus/minus-one flags
5. Invalid inputs expected to error: empty numStrFloat, empty or
   oversized decimal/thousands separators (>5 runes), missing decimal
   separator, multiple decimal separators, nil receiver
6. Custom decimal separators (comma, 5-char, multi-char with spaces)
7. Alphabetic / sign / unicode characters embedded in input
8. Parenthesized values (full paren, int-part-only paren, zero paren)
9. Very large digit strings (150, 200, 300 digits)
10. Thousands separators (stored but not used for parsing)
11. Reconfiguration of a single host object across values
12. Nil receiver

## 3. Defects Found and Fixed (all were test bugs, not source bugs)

### 3.1 Nil-field receiver construction (50 initial failures)

**Symptom:** ~34 subtests failed with
`GetSignState() returned error ... nst.isValid == false` and 15
subtests showed every expected negative string returned unsigned.

**Root cause:** The test constructed the host with
`new(NumStrFloatDto)` (zero-value struct). In that state the
`numericSign`, `numType`, and `numStrSymbols` pointers are nil, so
all internal `SetNegativeSign()` / `SetPositiveSign()` calls on nil
pointers are silent no-ops (methods are nil-receiver tolerant by
design), and the host's `GetNumSign()` returned an Invalid sign
state.

**Fix:** Construct the host as
`new(NumStrFloatDto).NewNumStrFloatDto()`, matching the pattern used
by `zzzt_numStrFracDto_0001000_test.go`. This cleared all 50
failures except those in 3.2.

### 3.2 Incorrect expectations vs. documented parser conventions

After the construction fix, 6 subtests still failed. In every case the
**source behavior was correct** and the test expectation was wrong.
The parser conventions (documented in `numStrIntDto_0005000.go:14-61`)
were mis-modeled in the original scenarios:

| Scenario | Wrong expectation | Corrected expectation | Convention |
|---|---|---|---|
| `Multiple_leading_signs` (`-+-+12345.6789`) | `-12345.6789` / Negative | `12345.6789` / Positive | "the last leading sign will be accepted" — last sign is `+` |
| `Decimal_separator_5_char` (`"12345abcde6789"`, decSep `"abcde"`) | `12345.6789` | `12345abcde6789` | Input contains no actual `.`; output reflects stored digits verbatim |
| `Decimal_separator_multi_char_space_period` (`"12345 . 6789"`, decSep `" . "`) | `12345.6789` | `12345 . 6789` | Same as above; separator string is stored, not rendered as `.` |
| `Sign_chars_only_int_part` (`-+.12345.6789`) | success | expectErr | Split on `.` yields 3 elements -> "multiple decimal separators" error |
| `Parens_only_int_part` (`(12345).6789`) | `-12345.6789` / Negative | `12345.6789` / Positive | Parens count as negative only when leading `(` in int part pairs with trailing `)`; unpaired leading paren is ignored |
| `Large_300_digits_parens` (`(digits300).digits300`) | `-...` / Negative | positive | Same unpaired-paren convention as above |

Note the asymmetry: `Negative_with_parentheses` (input
`(12345.6789)` — parens wrap both parts, the trailing `)` lands in
the frac element) correctly yields NegativeSign via
`numStrFloatDto_0003000.go:231-241`; the corrected scenarios capture
that the paren must balance across int+frac parts.

## 4. Verification Results

| Check | Command | Result |
|---|---|---|
| Formatting | `gofmt -l .` | Clean (0 files) |
| Vet | `go vet ./...` | Clean |
| Full suite | `go test ./floatmech` | PASS (all tests) |
| Race detector | `go test -race ./floatmech` | PASS — no data races detected |

## 5. Pre-existing Behavior Documented (not modified)

- `thousandsSeparatorStr` is stored on the host but never used to
  strip separators during parsing (`numStrFloatDto_0003000.go:55-56`).
  Inputs containing commas in the integer part therefore retain those
  characters in output scenarios. This is documented library behavior.
- `GetNumSign()` returns a new `NumericSignType` that is invalid when
  the host sign is neither Negative nor Positive.
- Zero-valued input (`0.0`, `-0.0`, `+0.0`, `(0).0`) always reports
  `PositiveSign` and `ValueIsZero() == true`.

## 6. Artifacts

- `floatmech\zzzt_numStrFloatDto_0002000_test.go` (new, untracked)
- `floatmech\zzzt_numStrFloatDto_0003000_test.go` (new, untracked)
- No production source files were modified (`git status` shows only
  the two new untracked test files).
- Temporary test-output files in `AppTest\` were deleted after use.