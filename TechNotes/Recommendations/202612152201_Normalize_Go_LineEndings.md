# Recommendation Analysis: Normalize Go Line Endings to LF

## Adding a `.gitattributes` File to the `floatmechops` Repository

| Field | Value |
| --- | --- |
| Report ID | 202612152201 |
| Report Date | 2026-12-15 22:01 |
| Recommendation | Add a `.gitattributes` file normalizing Go line endings to LF |
| Priority | **Medium** |
| Effort | **Low** (one file, ~10 lines) |
| Risk | **Low**, but requires a one-time coordinated renormalization |
| Source Finding | After Action Report `202612152158_AfterActionReportIsValid.md`, section 7.1 |
| Recommendation Status | **OPEN** — not yet implemented |

---

## 1. Executive Summary

Every one of the **72** `.go` files in this repository is checked out
to the working tree with **CRLF** (`\r\n`) line endings, while the
objects stored in git use **LF** (`\n`). This mismatch is invisible to
`go build`, `go vet`, and `go test` — all three pass — but it causes
`gofmt -l` to flag **all 72 files**, producing 72 lines of output for
**one** genuine formatting defect.

The signal-to-noise ratio of the repository's format gate is currently
**1 true positive per 72 reports (1.4%)**. A developer or an automated
agent running `gofmt -l .` cannot distinguish a real defect from the
background noise without performing manual triage.

The recommended fix is a small `.gitattributes` file that pins LF for
Go source files. This restores `gofmt -l` as a usable gate.

---

## 2. Background: How Git and Go Handle Line Endings

### 2.1 Git's Two-Layer Model

Git maintains a deliberate separation between what is **stored in the
repository** and what is **present in the working tree**:

| Layer | Purpose | Typical Content |
| --- | --- | --- |
| Blob (object database) | Canonical stored form | LF only |
| Working tree | What the editor and compiler see | OS-native (CRLF on Windows) |

Git converts between these layers based on configuration. The relevant
settings are:

| Setting | Meaning |
| --- | --- |
| `core.autocrlf` | `true` = convert LF to CRLF on checkout, CRLF to LF on commit. `input` = convert to LF on commit only. `false` = no conversion. |
| `core.eol` | Forces the checkout line ending (`crlf` or `lf`). Ignored unless `core.autocrlf` is `true` or `input`. |

### 2.2 Why Go Cares

`gofmt` treats a carriage return as **content**, not as a line-ending
convention. When it encounters `\r\n`, it considers the file
misformatted and rewrites it. This is the mechanism that produces the
72 false positives.

Two important qualifications:

1. **`go build`, `go vet`, and `go test` are unaffected.** The Go
   toolchain is tolerant of CRLF. All three pass cleanly on this
   repository today. This is precisely why the problem has gone
   unnoticed.
2. **`gofmt` is not tolerant.** It reports every CRLF file as
   misformatted.

---

## 3. Measured State of This Repository

The following measurements were taken on 2026-12-15.

### 3.1 Working Tree

| Measurement | Value |
| --- | --- |
| Total `.go` files | 72 |
| Files with CRLF endings | **72 (100%)** |
| Files with lone LF endings | 0 |
| Files with lone CR endings | 0 |

The working tree is uniformly CRLF. There is no mixed-ending file.

### 3.2 Repository Storage (git blobs)

Sampled via `git cat-file blob HEAD:<path>`:

| File | CR count in blob | LF count in blob |
| --- | --- | --- |
| `floatmech/numStrIntDto_0001000.go` | 0 | 1880 |
| `floatmech/numStrIntDto_0002000.go` | 0 | 174 |
| `floatmech/decimalFloat_0004000.go` | 0 | 153 |
| `floatmech/doc.go` | 0 | 29 |

**The repository already stores LF.** The CRLF endings exist only in
the working tree.

### 3.3 Active Configuration

| Setting | Value | Origin |
| --- | --- | --- |
| `core.autocrlf` | `true` | `C:/Program Files/Git/etc/gitconfig` (system-wide) |
| `core.eol` | *unset* | — |
| `.gitattributes` | **absent** | no file found anywhere in the repo |

### 3.4 Consequence

`gofmt -l .` reports **72 files** — that is, **every Go file in the
repository**. The true defect count is **1**.

| Metric | Value |
| --- | --- |
| Files reported by `gofmt -l` | 72 |
| Genuine formatting defects | 1 (`decimalFloat_0004000.go`) |
| False positives | 71 |
| Precision of the `gofmt -l` gate | **1.4%** |

---

## 4. The Problem, Described

### 4.1 The Symptom

Running `gofmt -l .` returns all 72 Go files. A developer cannot tell
which entries matter. An automated format gate is effectively useless:
it either fails always (so everyone ignores it) or must be disabled.

### 4.2 Why This Matters More Than It Appears

**Format gates fail by erosion, not by decree.** A check that is
always red is a check that everyone learns to skip. The 71 false
positives do not merely add noise — they train both human developers
and automated agents to treat `gofmt` as unreliable and to route around
it.

**It actively misled this task.** During the `NumStrIntDto` refactor I
drew two incorrect conclusions about formatting before isolating the
real defect:

1. I initially believed all 72 files had genuine formatting problems.
2. I then attempted isolation using a PowerShell string comparison,
   which produced a second false result because PowerShell's `-ne`
   operator ignores line-ending differences.

Only a byte-exact array comparison finally produced the correct
answer: **1** genuine defect.

The cost of this was three wasted verification rounds. Across a team,
that cost multiplies and recurs with every formatting-related task.

**It defeats comment formatting standards.** The project mandates a
70-character comment line limit (skill
`go-coding-style-source-code-comments`). When `gofmt` output cannot be
trusted, contributors stop running it and the standard degrades.

### 4.3 A Secondary Risk: Unintended Whole-File Rewrites

Because every file appears misformatted, a well-intentioned
`gofmt -w .` would rewrite all 72 files at once. That produces a
commit touching 72 files whose real content change is a single comment
block — an unreviewable diff that would conflict with every open branch
and every in-flight task.

### 4.4 Why It Has Not Been Fixed Already

The build and tests all pass, so nothing is *broken*. The problem is
latent rather than acute, and latent problems lose priority to visible
ones. That is exactly the situation `.gitattributes` resolves
permanently and cheaply.

---

## 5. The Recommended Solution

### 5.1 What `.gitattributes` Is

`.gitattributes` is a repository-level file that declares, per path
pattern, how git treats line endings and diffs. It lives at the
repository root and is itself version controlled, so the policy travels
with the clone.

Its key advantage over `core.autocrlf` is **scope and authority**:

| Mechanism | Scope | Shared with collaborators | Enforced |
| --- | --- | --- | --- |
| `core.autocrlf` | Per-clone, often system-wide | **No** | No |
| `.gitattributes` | Per-path, per-repository | **Yes** | Yes |

`core.autocrlf=true` is currently set in the **system-wide** Git
config, not in this repository. That setting belongs to the machine,
not the project. It varies between machines, which is precisely the
source of nondeterminism. `.gitattributes` overrides it and makes the
policy explicit and reproducible.

### 5.2 Recommended File Content

```gitattributes
# ===========================================================
# Line ending normalization policy for floatmechops
# ===========================================================

# Default: store LF in the repository, check out with LF.
# This overrides core.autocrlf on every machine that clones.
* text=auto eol=lf

# Go source is the project's primary artifact. Pin LF
# explicitly so gofmt -l works as a reliable gate.
*.go text eol=lf

# Go module and tooling files
go.mod  text eol=lf
go.sum  text eol=lf

# Documentation and configuration
*.md    text eol=lf
*.json  text eol=lf
*.yml   text eol=lf
*.yaml  text eol=lf

# Never touch these
*.exe   binary
*.dll   binary
*.zip   binary
*.gz    binary
```

### 5.3 How the Directives Work

| Directive | Effect |
| --- | --- |
| `text` | Normalize to LF in the repository; convert on checkout per `eol`. |
| `eol=lf` | Force LF in the working tree on checkout, regardless of platform. |
| `text=auto` | Let git detect binary vs text; normalize text files to LF. |
| `binary` | Disable all conversion and diffing for that pattern. |

The combination `* text=auto eol=lf` sets a safe default for every
file, and the explicit `*.go text eol=lf` rule makes the Go policy
unambiguous to any reader.

### 5.4 Interaction with Existing Configuration

`.gitattributes` takes precedence over `core.autocrlf`. Once committed:

- Windows developers with `core.autocrlf=true` will check out `.go`
  files with LF, because the repository policy is authoritative.
- The setting stays at `true` on those machines and does no harm.
- No per-developer action is required beyond a re-clone or renormalize.

---

## 6. Implementation Plan

### 6.1 Step 1 — Commit `.gitattributes`

Create `.gitattributes` at the repository root with the content in
section 5.2 and commit it. This alone establishes the policy.

### 6.2 Step 2 — Renormalize the Index

The committed files currently have LF blobs, so renormalization is
expected to be a no-op for `.go` files. Verify rather than assume:

```
git add --renormalize .
git status
```

If the `.go` files show no change, the repository storage was already
correct and only the checkout policy needed pinning.

### 6.3 Step 3 — Force a Clean Checkout

Existing working trees retain their CRLF files. Developers must refresh:

```
git rm --cached -r .
git reset --hard
```

Alternatively, delete the directory and re-clone.

### 6.4 Step 4 — Confirm

```
gofmt -l .
```

**Expected result before the fix:** 72 files listed.
**Expected result after the fix:** exactly 1 file listed
(`floatmech/decimalFloat_0004000.go`).

### 6.5 Step 5 — Fix the Remaining Real Defect

```
gofmt -w floatmech/decimalFloat_0004000.go
```

After this step `gofmt -l .` should report **zero** files, giving the
project a clean, meaningful format gate.

---

## 7. Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
| --- | --- | --- | --- |
| Large commit touching all 72 files | Medium | Low | Blobs already store LF, so the renormalize is expected to be a no-op. Verify with `git status` before pushing. |
| Conflicts with open branches | Medium | Medium | Land `.gitattributes` on the main branch first; rebase open branches afterward. |
| Developer confusion about who "owns" the setting | Low | Low | Document in `TechNotes`. `.gitattributes` is authoritative and self-explanatory. |
| IDE auto-rewrites files back to CRLF | Low | Medium | Configure the editor to respect `.gitattributes`; most modern IDEs do by default. |
| Editorconfig conflict | Low | Low | No `.editorconfig` currently exists. If one is added later, set `end_of_line = lf` to match. |

**Overall risk: LOW.** The critical fact is that git blobs already
store LF, so this change formalizes the existing storage format rather
than transforming it.

---

## 8. Expected Benefits

| Benefit | Description |
| --- | --- |
| Reliable format gate | `gofmt -l .` goes from 72 reports to 0-1, restoring its signal. |
| Reproducible builds | Every contributor and CI job sees byte-identical source. |
| Meaningful diffs | Commits touch only files that genuinely changed. |
| Zero per-developer burden | Policy travels with the clone; no local config required. |
| Cleaner agent automation | Automated agents can trust `gofmt` and act on its output. |

---

## 9. Related Findings

1. **`floatmech/decimalFloat_0004000.go`** has one genuine
   `gofmt` defect (a tab-indented doc comment block). Fix separately
   with a targeted `gofmt -w`.
2. **Deprecated `IsValid()` methods** remain on `NumericSignType`,
   `NumericValueType`, and `RoundingType`. Tracked in
   `202612152158_AfterActionReportIsValid.md`, section 7.3.
3. **`go vet` should be added to CI.** It surfaced missed call sites
   that pattern search did not.

---

## 10. Conclusion

The repository's Go line endings are in a state that is **accidentally
correct in storage but wrong in the working tree**. Git blobs already
contain LF; the working tree contains CRLF because a machine-level
`core.autocrlf=true` setting converts on checkout. No `.gitattributes`
file exists to override that setting at the project level.

The recommended fix is a single ~10-line file. Its cost is low and
one-time. Its benefit is permanent: it restores `gofmt` as a trusted,
high-precision gate for the entire project.

**Recommendation: IMPLEMENT.**