# After Action Report — Failing Tests: `zzzt_numStrFloatDto_0004000_test.go`

- **Date:** 2027-01-02 (~05:30 local / 11:20 UTC)
- **File under test:** `floatmech\zzzt_numStrFloatDto_0004000_test.go` (354 lines)
- **Test functions:** `TestNumStrFloatDto_CloneNoError_00010`, `TestNumStrFloatDto_CloneOnError_00010`
- **Package:** `github.com/MikeAustin71/floatmechops/floatmech`
- **Status at shutdown:** 16/20 scenarios PASS in each test function; **4 scenarios FAIL in both test functions** (same 4 subtests fail identically in both).

## Failing Scenarios (both CloneNoError and CloneOnError)

| Scenario | Host input (`numStrFloat`) | `SetNumStrFloat` behavior | Test expectation | Actual behavior |
|---|---|---|---|---|
| `empty_string_host` | `""` | Returns error ("Input parameter 'numStrFloat' is an empty string") | `expectValidClone: false` | Clone is **valid** |
| `no_decimal_separator` | `"12345"` (separator `.` not found) | Returns error | `expectValidClone: false` | Clone is **valid** |
| `empty_decimal_separator_string` | `"123.45"`, decimal sep `""` | Returns error ("'decimalSeparatorStr' is an empty string") | `expectValidClone: false` | Clone is **valid** |
| `empty_thousands_separator_string` | `"123.45"`, thousands sep `""` | Returns error ("'thousandsSeparatorStr' is an empty string") | `expectValidClone: false` | Clone is **valid** |

Failure message observed (both test functions):

```
zzzt_numStrFloatDto_0004000_test.go:246: <scenario>: expected an invalid clone, clone is valid
```

Line 246 is inside `verifyCloneResult`'s `else` branch (`tt.expectValidClone == false` path):

```go
if clone.IsValidNoError() {
    t.Errorf("%s: expected an invalid clone, clone is valid", tt.name)
    return
}
```

## Root Cause Analysis (established this session)

1. **The library does NOT invalidate the host object when `SetNumStrFloat` fails on input validation.**
   - `SetNumStrFloat` (`floatmech\numStrFloatDto_0001000.go:2487`) delegates to `numStrFloatUtil030.setNumStrFloat` (`floatmech\numStrFloatDto_0003000.go:70`). Validation errors (empty numStrFloat, empty separators, missing decimal separator, separator equality) are returned via `ePref.ErrorGenericFactory` **without** calling `setInvalidNumStrFloatDto()` (in `floatmech\numStrFloatDto_0009000.go`).
   - Because the host was created with `new(NumStrFloatDto).NewNumStrFloatDto()`, it remains in a **valid** state after a failed set. Cloning it therefore yields a valid clone.
2. **The test expectations are wrong, not the library.** For the 4 failing scenarios the assumption "failed `SetNumStrFloat` => invalid host => invalid clone" does not hold. The failed-set path leaves the host untouched/valid.
3. `CloneOnError()` also appears to **not return an error** for these hosts (earlier failure: `"expected error, got nil"` at test line ~341) — consistent with the host being valid; nothing is flagged invalid, so the clone succeeds silently.

### Decision needed next session

Choose the correct fix, in order of preference:

- **Option A (align tests with library behavior):** Set `expectValidClone: true` for the 4 scenarios and remove the "expect error" assertion in the `CloneOnError` test for cases where the host is valid. This may require adding a distinct field to `cloneScenario` (e.g. `expectSetError bool` / `expectCloneError bool`) so table rows can express "SetNumStrFloat errors but the resulting host is still valid".
- **Option B (change library behavior):** If the intended contract is that a failed `SetNumStrFloat` must leave the object invalid, add a `setInvalidNumStrFloatDto()` call on the validation-failure path in `numStrFloatUtil030.setNumStrFloat`. This is a **source-code behavior change** — confirm with the user before doing it; it could affect other tests/consumers.

## Fixes Already Applied This Session (do not redo)

- `zero_valued_host` scenario now fails-pass: it originally had empty `numStrFloat` (triggering the empty-string validation error path). Fixed by giving it real input: `numStrFloat: "0.0", decimalSeparatorStr: ".", thousandsSeparator: ","` and `expectValidClone: true`. It now PASSES.
- `populateCloneHost` (`zzzt_numStrFloatDto_0004000_test.go:185`) was briefly broken by an edit (missing closing brace); it is now syntactically correct — the `if err != nil { ... return nil }` block is followed by `return nsFloatDto` and the function closes properly at line ~210.
- `gofmt -w .` run repeatedly; file is gofmt-clean (last gofmt run produced no diff errors).

## Established Library Behaviors (reference — verified by passing tests)

- `SetNumStrFloat` validation rules (from `numStrFloatDto_0003000.go:70`): errors on empty `numStrFloat`, empty `decimalSeparatorStr`, empty `thousandsSeparatorStr`, `decimalSeparatorStr == thousandsSeparatorStr`, separators longer than the max rune limits, and when `numStrFloat` does not contain the decimal separator.
- `GetAbsValFloatNumStr()` returns the absolute value only (no sign): `"-987.654"` → `"987.654"`, `"-1.0"` → `"1.0"`.
- Leading zeros are stripped: `"000123.45"` → `"123.45"`.
- Comma decimal separator round-trips as-is: `"1234,56"` with thousands `.` stays `"1234,56"`.
- `CloneNoError()` / `CloneOnError()` both deep-copy via `numStrFloatUtil080.cloneInto` (`numStrFloatDto_0008000.go`).

## Environment / Tooling Notes

- Shell is Windows PowerShell 5.1. Bash heredocs (`cat << EOF`) fail; `rg` is unavailable — use the `grep` tool.
- `go test -v -run 'TestNumStrFloatDto_(CloneNoError|CloneOnError)_00010' ./floatmech/` from `D:\GoProjects\MikeAustin71\floatmechops` reproduces the 8 subtest failures (4 per function).
- AGENTS.md requires: LF line endings, UTF-8 no BOM; load skills `go-127-standards`, `go-range-loops`, `go-coding-test-guidelines` before editing `.go`/test files; run `gofmt -w` after edits and verify with `gofmt -l .` (must report zero files).

## Next Session Plan (in order)

1. Decide Option A vs Option B above (Option A recommended unless the user states the invalid-on-error contract is intended).
2. If Option A: add fields to the `cloneScenario` struct as needed; update the 4 table rows and the `CloneOnError` test's error assertion; run the two test functions to green.
3. Continue with the remaining planned work: create `zzzt_numStrFloatDto_0005000_test.go` with 20 scenarios each for `CopyIn()` (host methods at `numStrFloatDto_0001000.go:177`) and `CopyOut()` (`numStrFloatDto_0001000.go:262`). Scenario ideas: nil receiver, nil source/dest, self-copy no-op, valid source, negative, zero, ±1, high precision, alternate separators, large integers, post-copy independence, repeated copies.
4. Keep each test file under 1,000 lines; split into `_0006000_test.go` if exceeded.
5. Final verification: `gofmt -l .` (expect empty), `go vet ./...`, `go test ./...`.

## Completed Earlier (context)

- Source-code doc comments added for `GetAbsValueFractionString`, `GetAbsValueIntegerRunes`, `GetAbsValueIntegerStr` (`numStrFloatDto_0001000.go`) and `numStrFloatUtil020.getAbsValueFractionRunes`, `getAbsValueIntegerRunes` (`numStrFloatDto_0002000.go`).
- Bug fixed in `numStrFloatDto_0002000.go` (~line 277): `getAbsValueIntegerRunes` copied from `fracElement.decimalSeparatorRunes`; corrected to `intElement.thousandsSeparatorRunes`.
- `zzzt_numStrFloatDto_0003000_test.go` created — 8 scenarios per method for the four `GetAbsValue*` methods; all passing.