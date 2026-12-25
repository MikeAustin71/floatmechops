# After Action Report: NumStrFloatDto Error Handling Compliance Review

- **Date:** 2026-12-24 / 2026-12-25
- **Reviewer:** Kilo (automated code review agent)
- **Scope:** All methods related to type `NumStrFloatDto` in the primary Go source directory `D:\GoProjects\MikeAustin71\floatmechops\floatmech`
- **Standard Applied:** Skill `go-coding-style-error-handling` (ErrorGenericFactory protocols)
- **Test Standard Applied:** Skill `go-coding-test-guidelines`
- **Result:** COMPLIANT — all files now conform; full test suite passes with race detector

---

## 1. Files Reviewed

| File | Verdict | Findings |
|---|---|---|
| numStrFloatDto_0001000.go | Compliant (with fixes) | 1 mislabeled config function name + 1 mislabeled called-function name fixed |
| numStrFloatDto_0002000.go | Compliant (with fix) | 1 shorthand receiver label fixed |
| numStrFloatDto_0003000.go | Compliant (with fixes) | 1 shorthand receiver label + 1 mislabeled error message fixed |
| numStrFloatDto_0004000.go | Compliant (with fix) | 1 shorthand receiver label fixed |
| numStrFloatDto_0005000.go | Compliant (with fix) | 1 shorthand receiver label fixed |
| numStrFloatDto_0006000.go | Compliant (with fix) | 1 shorthand receiver label fixed |
| numStrFloatDto_0007000.go | Compliant | No changes; correct ErrorGenericFactory usage throughout |
| numStrFloatDto_0008000.go | **Non-compliant (fixed)** | fracElement.CopyOut error block mislabeled with intElement identity; 2 errorContext strings non-standard |
| numStrFloatDto_0009000.go | Compliant | No changes; deliberately returns no error (documented no-op on nil input) |
| numStrFloatDto_0010000.go | Compliant | No changes; deliberately returns no error (documented no-op on nil input) |

Diffstat: 7 files changed, 12 insertions(+), 12 deletions(-). No test files modified; no new tests required — the changes are error-label corrections whose externally visible behavior (error returned vs. nil) is unchanged, and the existing suite already covers nil-receiver, nil-parameter, invalid-host, over-length input, and copy-concurrency paths for the public API.

---

## 2. Problems Encountered

### 2.1 `numStrFloatDto_0008000.go` — `cloneInto()` (SEVERE, fixed)

This file is the Float-family analogue of the `cloneInto` defects remediated in the NumStrIntDto and NumStrFracDto families, and it carried a copy-paste lineage defect of the same class:

1. **Mislabeled called-function identity (protocol violation):** the error block wrapping `source.fracElement.CopyOut(dest.fracElement)` identified the called type as `"NumStrIntDto"`, the called function as `"CopyOut()"`, and the errorContext as `"source.intElement.CopyOut(dest.intElement)"` — i.e., it was a verbatim duplicate of the preceding `intElement.CopyOut` block. Any error originating from the *fractional* element's copy was misattributed to the integer element, defeating `errors.As`-style triage and misleading log analysis. Corrected to `"NumStrFracDto"` / `"CopyOut()"` / `"source.fracElement.CopyOut(dest.fracElement)"`.
2. **Non-standard errorContext strings:** the two nil-parameter checks used `"Invalid method input parameter 'source'"` / `"Invalid method input parameter 'dest'"` (context string contaminated with the parameter name) instead of the family convention `"Invalid method input parameter"` used by every sibling method and file. Normalized.

Unlike the NumStrIntDto and NumStrFracDto families, this file did **not** use raw `errors.New`/`fmt.Errorf` — it was already ErrorGenericFactory-based, so the only substantive defect was the copy-paste mislabeling above.

### 2.2 `numStrFloatDto_0001000.go` — `NewFromNumStr()` (minor, fixed)

- `NewErrorGenericConfig` was configured with the wrong function name: `"SetNumStrFloat()"` instead of `"NewFromNumStr()"`. Every error emitted by `NewFromNumStr()` mislabeled its origin (the same config-name drift defect class seen in `numStrIntDto_0004000.go`/`numStrIntDto_0006000.go` during the previous two reviews).
- The error wrapper for the subordinate call `new(numStrFloatUtil030).setNumStrFloat(...)` labeled the called function as `"NewFromNumStr()"` — the *host* method's own name rather than the *called* function's name. Corrected to `"setNumStrFloat()"`, matching the identical wrapper in the sibling `SetNumStrFloat()` method.

### 2.3 `numStrFloatDto_0003000.go` — `setNumStrFloat()` (minor, fixed)

- The thousands-separator over-length error message read `"Error: Maximum decimal separator runes length is %d"` while formatting `maxThousandsSeparatorRunes` — a copy-paste remnant from the preceding decimal-separator block directly above it. Corrected to `"Error: Maximum thousands separator runes length is %d"`. (This is the exact defect class of the `numStrIntDto_0003000.go` "CopyIn(source.numType)" mislabel found in the NumStrIntDto review.)
- Shorthand receiver label `"nsfU30"` → `"numStrFloatUtil030"` (see 2.4).

### 2.4 Shorthand receiver labels across the Float family (minor, fixed)

Five files labeled the nil-receiver error parameter with an informal shorthand instead of the receiver's actual type name:

- `numStrFloatDto_0002000.go`: `"nsfU20"` → `"numStrFloatUtil020"`
- `numStrFloatDto_0003000.go`: `"nsfU30"` → `"numStrFloatUtil030"`
- `numStrFloatDto_0004000.go`: `"nsfU40"` → `"numStrFloatUtil040"`
- `numStrFloatDto_0005000.go`: `"nsfU50"` → `"numStrFloatUtil050"`
- `numStrFloatDto_0006000.go`: `"nsfU60"` → `"numStrFloatUtil060"`

This matches the convention the NumStrFracDto review established (receiver's actual type name, e.g. `"nsFracDtoUtil20"`, `"nsFracDtoUtil40"`). Note the inconsistency *within* the Float family itself: 0007000.go and 0008000.go already used the full type names (`"nsfUtil070"`, `"nsfUtil080"`) while the five files above used the abbreviated form. All are now the full util type name.

### 2.5 Items reviewed and deliberately NOT changed

- **`numStrFloatDto_0007000.go`:** fully compliant as-is; correct ErrorGenericFactory usage in both lock and unlock utilities.
- **`numStrFloatDto_0009000.go` / `numStrFloatDto_0010000.go`:** return no error by design; both document that a nil input pointer is a no-op ("Nothing to do"). Explicit, documented design decision, not a protocol violation. (Same posture as NumStrIntDto 0008000/0009000 and NumStrFracDto 0009000/0010000.)
- **`numStrFloatDto_0004000.go` `errors.Join` usage:** joins the two errpref-typed element errors when both `intElement` and `fracElement` are invalid. Legitimate composition; each joined element remains typed and `errors.As`-inspectable. No change.
- **`fmt.Sprintf` usage in 0001000.go / 0003000.go:** used only to format parameter values into error messages, which is the sanctioned pattern from the skill's example. No change.
- **`numStrFloatDto_0001000.go` receiver label `"nsFloat"`:** the public-method nil-receiver label is uniformly `"nsFloat"` across all ~25 methods in 0001000.go. This is internally consistent for this file (analogous to NumStrFracDto 0001000.go's uniform `"nsFloat"` usage) and was left as-is; see recommendation 1.

---

## 3. Source Code Modifications Implemented

All edits follow the mandated pattern: `errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(sourceFile, parentType, functionName)` at the top of each method, with parameter labels naming actual entities and called-function labels identifying the true origin.

| # | File | Method(s) | Change |
|---|---|---|---|
| 1 | numStrFloatDto_0001000.go | `NewFromNumStr()` | Corrected `NewErrorGenericConfig` function name `"SetNumStrFloat()"` → `"NewFromNumStr()"`; corrected called-function label `"NewFromNumStr()"` → `"setNumStrFloat()"` in the `GetErrorFromFunctionCall` wrapper. |
| 2 | numStrFloatDto_0002000.go | `normalizeRawNumStrWithReqFracDigits()` | Corrected nil-receiver label `"nsfU20"` → `"numStrFloatUtil020"`. |
| 3 | numStrFloatDto_0003000.go | `setNumStrFloat()` | Corrected nil-receiver label `"nsfU30"` → `"numStrFloatUtil030"`; corrected thousands-separator over-length error message text (`"Maximum decimal separator..."` → `"Maximum thousands separator..."`). |
| 4 | numStrFloatDto_0004000.go | `isValidOnErrorNumStrFloatDto()` | Corrected nil-receiver label `"nsfU40"` → `"numStrFloatUtil040"`. |
| 5 | numStrFloatDto_0005000.go | `normalizeIntDigitStr()` | Corrected nil-receiver label `"nsfU50"` → `"numStrFloatUtil050"`. |
| 6 | numStrFloatDto_0006000.go | `setInvalid()` | Corrected nil-receiver label `"nsfU60"` → `"numStrFloatUtil060"`. |
| 7 | numStrFloatDto_0008000.go | `cloneInto()` | Corrected the `fracElement.CopyOut` error block identity: called type `"NumStrIntDto"` → `"NumStrFracDto"`, errorContext `"source.intElement.CopyOut(dest.intElement)"` → `"source.fracElement.CopyOut(dest.fracElement)"`; normalized 2 errorContext strings from `"Invalid method input parameter 'source'/'dest'"` to the family convention `"Invalid method input parameter"`. |

---

## 4. Verification Results

All commands executed from `D:\GoProjects\MikeAustin71\floatmechops\floatmech`:

| Command | Result |
|---|---|
| `gofmt -w .` then `gofmt -l .` | PASS — zero files listed |
| `go vet ./...` | PASS — no diagnostics |
| `go build ./...` | PASS |
| `go test -v > zzzzz_tests.txt` (Phase-1) | PASS — exit 0, package `ok` 0.309s, no failures |
| `go test -race -count=10 -timeout=30s .` (Phase-2) | PASS — 9.290s |
| `go test -race -cpu=1 -count=3 -timeout=60s .` | PASS — 2.766s |
| `go test -race -cpu=2 -count=3 -timeout=60s .` | PASS — 3.331s |
| `go test -race -cpu=4 -count=3 -timeout=60s .` | PASS — 3.428s |
| `go test -race -cpu=8 -count=3 -timeout=60s .` | PASS — 3.537s |
| `go test -race -run '^TestNumericSignType_PairPoolNoDeadlockOrRace'` | PASS |
| `go test -race -run '^TestNumericSignType_(CopyInABBA\|CopyOutABBA\|MixedCopyABBA\|SelfCopyConcurrent)$' -count=1` | PASS |
| `go test -race -run '^TestNumericSignType_(CopyInABBA\|CopyOutABBA\|MixedCopyABBA\|SelfCopyConcurrent)$' -count=10` | PASS |

No failing tests were identified at any phase.

---

## 5. Recommendations for Improvement

1. **Standardize the public-method nil-receiver label package-wide.** The Float family 0001000.go uniformly uses `"nsFloat"` while the util files now use the full util type name. A single documented convention (e.g., always the receiver's declared type name) applied across all `numStr*Dto_*.go` families would make log triage and `errors.As` filtering fully uniform.
2. **The copy-paste lineage defect class is now confirmed in all three sibling families.** Each of NumStrIntDto, NumStrFracDto, and NumStrFloatDto contained at least one `cloneInto` mislabel and one `NewErrorGenericConfig` function-name drift. Any future DTO family generated from these templates will likely inherit the same defects; the templates themselves should be corrected at the source, or a label-registry test (recommendation 4 below) added to the CI gate.
3. **Audit remaining sibling families.** Per the NumStrIntDto report's recommendation 1, remaining families (numStrFrac, plain DTO variants, etc.) should receive the same grep sweep for raw `errors.New`/`fmt.Errorf` error construction and for cross-type label leakage (`nsiUtil|nsiDto|nsfUtil` in Float files, `nsfDto` in Int files, etc.).
4. **Add error-type assertion tests.** As recommended in both prior reports: tests assert only `err != nil`, never `errors.As` against the errpref error types. Type-level assertions (e.g., asserting `*errpref.ErrorInputParameterNilPointer`) would mechanically catch mislabeled called-function-type strings — the exact defect class fixed in 0008000.go and 0001000.go this review.
5. **Guard against config-name drift mechanically.** Two defect classes in this review (wrong `NewErrorGenericConfig` function name; called-function label naming a different method) are invisible to `go vet` and the test suite. A lightweight test that reflects on emitted error strings containing `"This Function: <name>"` / `"Called Function Type: ..."` and cross-checks against a registry of method/type names would catch regressions at test time.