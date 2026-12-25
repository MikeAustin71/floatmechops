# After Action Report: NumStrFracDto Error Handling Compliance Review

- **Date:** 2026-12-24 / 2026-12-25
- **Reviewer:** Kilo (automated code review agent)
- **Scope:** All methods related to type `NumStrFracDto` in the primary Go source directory `D:\GoProjects\MikeAustin71\floatmechops\floatmech`
- **Standard Applied:** Skill `go-coding-style-error-handling` (ErrorGenericFactory protocols)
- **Test Standard Applied:** Skill `go-coding-test-guidelines`
- **Result:** COMPLIANT — all files now conform; full test suite passes with race detector

---

## 1. Files Reviewed

| File | Verdict | Findings |
|---|---|---|
| numStrFracDto_0001000.go | Compliant (with fix) | 1 wrong called-function-type label fixed |
| numStrFracDto_0002000.go | Compliant (with fixes) | 3 mislabeled parameter labels fixed |
| numStrFracDto_0003000.go | Compliant (with fixes) | 1 shorthand receiver label + 2 doc-comment parameter names fixed |
| numStrFracDto_0004000.go | Compliant (with fix) | 1 shorthand receiver label fixed |
| numStrFracDto_0005000.go | Compliant (with fixes) | 2 mislabeled parameter labels fixed (wrong type name from copy-paste lineage) |
| numStrFracDto_0006000.go | **Non-compliant (fixed)** | Raw `errors.New` construction removed; boolean-expression labels normalized |
| numStrFracDto_0007000.go | Compliant | No changes; correct ErrorGenericFactory usage throughout |
| numStrFracDto_0008000.go | Compliant (with fix) | 1 boolean-expression parameter label normalized |
| numStrFracDto_0009000.go | Compliant | No changes; deliberately returns no error (documented no-op on nil input) |
| numStrFracDto_0010000.go | Compliant | No changes; deliberately returns no error (documented no-op on nil input) |

Diffstat: 7 files changed, 18 insertions(+), 23 deletions(-). No test files modified; no new tests required — the changes are error-label and protocol corrections whose externally visible behavior (error vs. nil) is unchanged, and the existing suite already covers nil-receiver, nil-parameter, invalid-host, empty/over-length input, and copy-concurrency paths for the public API.

---

## 2. Problems Encountered

### 2.1 `numStrFracDto_0006000.go` — `cloneInto()` (protocol violation, fixed)

- **Raw error construction:** the `!isValid` branch constructed a plain `errors.New(...)` error and passed it as the wrapped inner error of `GetErrorFromFunctionCall`. The stdlib error carried no errpref context and could not be matched with `errors.As` against `errpref` error types. The raw construction was deleted; the wrapped error now flows directly into `GetErrorFromFunctionCall` (which supplies the errpref context itself), matching the pattern used in the sibling `numStrIntDto_0003000.go` after its remediation.
- **Import cleanup:** with `errors.New` removed, the `errors` import became unused and was removed.
- **Label normalization:** parameter labels `"source == nil"` / `"dest == nil"` (boolean expressions) were replaced with the parameter names `"source"` / `"dest"`, and the errorContext strings were normalized to the family convention `"Invalid method input parameter"`.

### 2.2 `numStrFracDto_0001000.go` — `SetPureFracDigits()` (mislabeled error, fixed)

- The error wrapper for the subordinate call `new(numStrFracDtoUtil080).setPureFracDigits(...)` identified the called function type as `"numStrFracDtoUtil070"` — the wrong type. Corrected to `"numStrFracDtoUtil080"` so emitted errors identify the true origin (util070 is the lock-pair utility, an entirely different component).

### 2.3 Cross-type copy-paste label defects (fixed)

The NumStrFracDto files share copy-paste lineage with the NumStrIntDto family, which left several parameter labels naming entities that do not exist in this type's domain:

- `numStrFracDto_0002000.go` (`isValidOnErrorNumStrFracDto`):
  - Nil-receiver parameter label `"nsfUtil20"` (shorthand) → `"nsFracDtoUtil20"`.
  - Nil-input parameter label `"nsfUtil20"` (same shorthand reused for the *input parameter* position, conflating receiver and parameter identity) → `"nsFracDto"`.
  - `GetErrorNativeToFunction` parameter label `"nsiDto.intDigitsAbsValueRunes"` — an integer-type parameter name from the NumStrIntDto lineage → `"nsFracDto.fracDigitsAbsValueRunes"`.
- `numStrFracDto_0005000.go` (`setValidZeroNumStrFracDto`):
  - Nil-receiver parameter label `"nsiUtil50"` → `"nsFracDtoUtil50"`; error message normalized to `"Error: Pointer receiver is 'nil'"`.
  - Nil-input parameter label and error message named `"nsIntDto"` (the wrong type entirely) → `"nsFracDto"`.
- `numStrFracDto_0003000.go` (`setInvalid`): shorthand receiver label `"nsiUtil30"` → `"nsFracDtoUtil30"`; doc-comment parameter name `nsIntDto` → `nsFracDto` (2 sites).
- `numStrFracDto_0004000.go` (`setDecimalSeparatorRunes`): shorthand receiver label `"nsiUtil40"` → `"nsFracDtoUtil40"`.
- `numStrFracDto_0008000.go` (`setPureFracDigits`): boolean-expression parameter label `"nsFracDto == nil"` and errorContext `"Invalid method input parameter 'nsFracDto'"` → `"nsFracDto"` / `"Invalid method input parameter"`.

### 2.4 Items reviewed and deliberately NOT changed

- **`numStrFracDto_0007000.go`, `numStrFracDto_0009000.go`, `numStrFracDto_0010000.go`:** fully compliant as-is. 0009000/0010000 return no error by design with explicit no-op-on-nil documentation.
- **`numStrFracDto_0002000.go` `GetErrorNativeToFunction` for the `isValid == false` condition:** sanctioned by the skill ("Validation or internal logic failures produce either a wrapped validator error or an ErrorNativeToFunction error") and consistent with the NumStrIntDto precedent. Left as-is.
- **`errors.Join` usage in 0001000.go `CopyIn`/`CopyOut` and 0002000.go validator:** joins the unlock error or setInvalid error with the primary wrapped error. This is legitimate composition of errpref errors (each element remains typed and `errors.As`-inspectable); no change.
- **`fmt.Sprintf` usage in 0004000.go / 0008000.go:** used only to format the over-length parameter value into the errorMessage argument, which is the sanctioned pattern from the skill's example. No change.
- **Pre-existing observation (out of scope, flagged only):** in `numStrFracDto_0008000.go` `setPureFracDigits`, the `decimalSeparatorRunes` length validation occurs *after* the temp object has already been mutated and after parsing — an empty-after-default check at line ~202 is dead code because line ~188 already substitutes `"."` for an empty separator. Behavior is unaffected; noted for future refactoring.

---

## 3. Source Code Modifications Implemented

All edits follow the mandated pattern: `errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(sourceFile, parentType, functionName)` at the top of each method, with the four specialized error constructors used in the correct contexts and parameter labels naming actual parameters (never boolean expressions or foreign type names).

| # | File | Method(s) | Change |
|---|---|---|---|
| 1 | numStrFracDto_0001000.go | `SetPureFracDigits()` | Corrected called-function-type label `"numStrFracDtoUtil070"` → `"numStrFracDtoUtil080"`. |
| 2 | numStrFracDto_0002000.go | `isValidOnErrorNumStrFracDto()` | Corrected 3 parameter labels: `"nsfUtil20"` (both nil checks) → `"nsFracDtoUtil20"` / `"nsFracDto"`; `"nsiDto.intDigitsAbsValueRunes"` → `"nsFracDto.fracDigitsAbsValueRunes"`. |
| 3 | numStrFracDto_0003000.go | `setInvalid()` | Corrected receiver label `"nsiUtil30"` → `"nsFracDtoUtil30"`; doc-comment parameter name `nsIntDto` → `nsFracDto` (2 sites). |
| 4 | numStrFracDto_0004000.go | `setDecimalSeparatorRunes()` | Corrected receiver label `"nsiUtil40"` → `"nsFracDtoUtil40"`. |
| 5 | numStrFracDto_0005000.go | `setValidZeroNumStrFracDto()` | Corrected 2 parameter labels from the wrong type (`"nsiUtil50"`, `"nsIntDto"`) to `"nsFracDtoUtil50"`, `"nsFracDto"`; normalized error message text. |
| 6 | numStrFracDto_0006000.go | `cloneInto()` | **Removed raw `errors.New` construction** and the unused `errors` import; normalized boolean-expression parameter labels `"source == nil"` / `"dest == nil"` to parameter names. |
| 7 | numStrFracDto_0008000.go | `setPureFracDigits()` | Normalized boolean-expression parameter label `"nsFracDto == nil"` to `"nsFracDto"`. |

---

## 4. Verification Results

All commands executed from `D:\GoProjects\MikeAustin71\floatmechops\floatmech`:

| Command | Result |
|---|---|
| `gofmt -w .` then `gofmt -l .` | PASS — zero files listed |
| `go vet ./...` | PASS — no diagnostics (also confirms no mutex-by-value copies) |
| `go build ./...` | PASS |
| `go test -v > zzzzz_tests.txt` (Phase-1) | PASS — exit 0, package `ok` 0.280s, no failures |
| `go test -race -count=10 -timeout=30s .` (Phase-2) | PASS — 9.544s |
| `go test -race -cpu=1 -count=3 -timeout=60s .` | PASS |
| `go test -race -cpu=2 -count=3 -timeout=60s .` | PASS |
| `go test -race -cpu=4 -count=3 -timeout=60s .` | PASS |
| `go test -race -cpu=8 -count=3 -timeout=60s .` | PASS |
| `go test -race -run '^TestNumericSignType_PairPoolNoDeadlockOrRace'` | PASS |
| `go test -race -run '^TestNumericSignType_(CopyInABBA\|CopyOutABBA\|MixedCopyABBA\|SelfCopyConcurrent)$' -count=1` | PASS |
| `go test -race -run '^TestNumericSignType_(CopyInABBA\|CopyOutABBA\|MixedCopyABBA\|SelfCopyConcurrent)$' -count=10` | PASS |

No failing tests were identified at any phase.

---

## 5. Recommendations for Improvement

1. **Label-convention audit for remaining families.** The same copy-paste label defects (`nsiUtilNN` shorthand, `nsiDto`/`nsIntDto` names leaking into Frac/Float families) were found in three sibling families during the NumStrIntDto and NumStrFracDto reviews. A single grep sweep (`nsiUtil|nsiDto|nsIntDto` across all `numStr*Dto_*.go` files) would enumerate the remaining instances for one consolidated cleanup commit.
2. **Dead code in `numStrFracDto_0008000.go` `setPureFracDigits`.** The `len(decimalSeparatorRunes) == 0` check after the empty-string defaulting is unreachable (an empty separator is replaced with `"."` earlier). Either remove the dead branch or validate the caller-supplied separator *before* mutating the temp object.
3. **Add error-type assertion tests.** As recommended in the NumStrIntDto report, tests assert only `err != nil`, never `errors.As` against `errpref.ErrorInputParameterNilPointer` etc. Type-level assertions would automatically catch mislabeled called-function-type strings (the `numStrFracDtoUtil070` vs `080` defect in this review) at test time.
4. **Guard against future config-label drift.** Two of the three defect classes in this review (wrong called-function type; boolean-expression parameter labels) are invisible to `go vet` and the test suite. A lightweight test that reflects on emitted error strings containing `"Called Function Type: ..."` and cross-checks against a registry of util type names would catch regressions mechanically.
5. **Standardize the nil-receiver label convention.** The `errpref` parameter label for a nil receiver now uses the receiver's actual type name (`"nsFracDtoUtil20"`, `"nsFracDtoUtil40"`, etc.) in the Frac family. Extend the same convention to the Float family and any remaining shorthand (`nsfUtilNN`, `nsiUtilNN`) occurrences package-wide for uniform log triage.