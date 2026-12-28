# Running Dedicated ABBA Race Tests - Procedures & Notes

**Date:** 2026-12-27 22:20
**Scope:** Types guarded by `orderedFloatMechMutex` that expose `CopyIn()` / `CopyOut()` pair-locking methods.
**Reference implementation:** `floatmech/zzzt_numStrNumSymbolDto_0002000_test.go`

---

## 1. What an ABBA Race Test Is For

A standard functional test proves a copy method returns the correct values. It proves
nothing about **locking**. The specific failure mode these tests exist to catch is:

- Worker 1 calls `a.CopyIn(b)` and locks `a` then `b`.
- Worker 2 calls `b.CopyIn(a)` and locks `b` then `a`.

If lock acquisition order depends on call-site argument order rather than on a global
ordering rule, the two workers deadlock. This class of bug is invisible to unit tests
that run sequentially, and it is intermittent in production.

`orderedFloatMechMutex.lockID()` is the mitigation: it assigns each mutex a globally
unique, lazily-initialized ID, and `lockOpsFloatMechMutex` acquires a pair in strictly
ascending ID order. The ABBA test is the evidence that this ordering actually holds.

**The central insight:** an ABBA test that has never been observed to fail is not
evidence of anything. See section 5.

---

## 2. Required Test Structure

Five tests per type. Each maps to a distinct contention pattern:

| Test | Pattern | Catches |
|---|---|---|
| `Test<Type>_CopyInABBA` | `a.CopyIn(b)` vs `b.CopyIn(a)` | True AB-BA deadlock on the pair lock |
| `Test<Type>_CopyOutABBA` | `a.CopyOut(b)` vs `b.CopyOut(a)` | Same, via the other entry point |
| `Test<Type>_MixedCopyABBA` | `a.CopyIn(b)` vs `a.CopyOut(b)` | Contention on one shared pair, mixed methods |
| `Test<Type>_SelfCopyConcurrent` | `a.CopyIn(a)` / `a.CopyOut(a)` | Self-copy short-circuit; single-mutex path |
| `Test<Type>_PairPoolNoDeadlockOrRace` | N workers over a shared object pool | N-way deadlock, lazy `lockID()` init races |

### 2.1 The shared runner

The four ABBA tests should share one private harness rather than duplicating the
goroutine scaffolding four times. Signature:

```go
func <type>ABBA0005000Run(
	t *testing.T,
	first  func(a, b *Type) error,
	second func(a, b *Type) error,
	check  func(a, b *Type) error,
)
```

Harness requirements:

1. **Fresh objects per iteration.** `a := new(Type); b := new(Type)` inside the loop,
   not outside. Reusing the pair across iterations lets a lock left held in iteration
   *N* mask a bug in iteration *N+1*.
2. **Start barrier.** A `chan struct{}` closed once to release both workers
   simultaneously. Without it the two goroutines may never actually overlap and the
   test passes vacuously.
3. **Buffered error channel.** `make(chan error, 2)` — one slot per worker. An
   unbuffered channel means a worker that errors blocks forever sending, which reads
   as a hang rather than a failure.
4. **Deadline guard.** `time.NewTimer(...)` with a `select` on the result channel.
   A deadlock blocks `wg.Wait()` permanently; `go test -timeout` eventually kills it,
   but a local deadline produces a fast, self-identifying failure message.
5. **`t.Helper()`** on the harness so failure line numbers point at the calling test.

### 2.2 The post-condition check

The `check` callback runs **after** both workers exit. Its job is twofold:

- **Convergence:** both objects must hold identical state.
- **Lock release:** every public getter acquires the object's mutex. A successful
  getter call therefore *proves* the worker released its lock. A leaked lock shows up
  as a hang on the next access, not as a silent wrong value.

### 2.3 The pool test

Distinct from the ABBA tests. Configuration constants:

```go
numObjects   = 10
numWorkers   = 12
itersPerWork = 3000
numMethods   = 9   // one switch arm per contended operation
```

Why the pool catches what ABBA tests miss: pool objects are allocated independently, so
their `lockID()` values are **unrelated to their pool indices**. Random `(i, j)` index
selection therefore produces genuine lock-order collisions in both directions. An index
ordered by allocation would be a weaker test.

Include in the random operation mix: both `CopyIn` and `CopyOut`, every public
`SetOverride*` writer, at least one getter, and `CloneNoError`. The `CloneNoError` arm
should assert the returned clone is non-nil **and** `clone != host` — aliasing is a
separate bug class from deadlock.

---

## 3. Execution Procedure

All commands run from `D:\GoProjects\MikeAustin71\floatmechops\floatmech`.

### Step 1 — Format and vet

```
gofmt -w .
gofmt -l .
go vet ./...
```

`go vet` also verifies no struct containing `orderedFloatMechMutex` or `sync.Mutex` is
ever copied by value. Expect zero output from each.

### Step 2 — Phase-1 functional run

```
go test -v -timeout=300s . > zzzzz_tests.txt 2>&1
```

`zzzzz_tests.txt` is a scratch artifact and is not committed.

### Step 3 — Targeted ABBA run, single pass

```
go test -race -run "Test<Type>_(CopyInABBA|CopyOutABBA|MixedCopyABBA|SelfCopyConcurrent)" -count=1 -timeout=180s
```

### Step 4 — Targeted ABBA run, repeated

```
go test -race -run "Test<Type>_(CopyInABBA|CopyOutABBA|MixedCopyABBA|SelfCopyConcurrent)" -count=10 -timeout=600s
```

### Step 5 — Pool deadlock test

```
go test -race -run "^Test<Type>_PairPoolNoDeadlockOrRace$" -count=10 -timeout=120s
```

### Step 6 — Full-suite race, repeated

```
go test -race -count=10 -timeout=30s .
```

### Step 7 — GOMAXPROCS sweep

```
go test -race -cpu=1 -count=3 -timeout=60s .
go test -race -cpu=2 -count=3 -timeout=60s .
go test -race -cpu=4 -count=3 -timeout=60s .
go test -race -cpu=8 -count=3 -timeout=60s .
```

Single-threaded (`-cpu=1`) is the most valuable of the four: it maximizes the number of
preemption points per lock acquisition and is the setting most likely to surface an
ordering bug.

---

## 4. Reading the Results

Count outcomes from the captured file rather than eyeballing the tail:

```powershell
$c = Get-Content zzzzz_tests.txt
"PASS=$(($c | Select-String -Pattern '^--- PASS').Count) FAIL=$(($c | Select-String -Pattern '^--- FAIL').Count)"
```

Baseline for this package after the `NumStrNumSymbolDto` stress tests were added:
**350 PASS / 0 FAIL.** A regression in that count is a real failure, not noise.

---

## 5. Notes

### 5.1 A passing race test proves nothing until you have seen it fail

This is the most important note in this document.

A concurrency test can pass forever while testing nothing — if the barrier never produces
overlap, if the pair lock is accidentally degenerate, or if the assertion is too weak to
observe the fault. "All green" is not evidence.

**Procedure: mutation-test the lock ordering.** Back up the pair-lock helper, deliberately
degrade it, confirm the tests fail, then restore.

```powershell
Copy-Item floatmech\<type>_0003000.go floatmech\<type>_0003000.go.bak -Force
```

Then in `lockPair<Type>Types`, change:

```go
err := new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(&a.mu, &b.mu)
```

to:

```go
err := new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(&a.mu, &a.mu)
```

Collapsing the pair onto one mutex destroys the ordering guarantee. The ABBA tests must
now **fail with a deadlock stack trace**. Confirmed 2026-12-27 against
`NumStrNumSymbolDto`: `TestNumStrNumSymbolDto_CopyInABBA` deadlocked immediately with a
trace through `CopyIn`, exit status 2. That failure is the proof the test has teeth.

Restore immediately and verify with git:

```powershell
Move-Item -Force floatmech\<type>_0003000.go.bak floatmech\<type>_0003000.go
git diff --stat
```

`git diff` must show no change to the helper. Never leave a mutation in the tree.

### 5.2 PowerShell reports false FAILs — use cmd for exit codes

Running `go test` and reading `$LASTEXITCODE` in PowerShell produced **FAIL at every
GOMAXPROCS setting** while the test output simultaneously read `ok`.

Cause: PowerShell treats stderr output from a native command as an error record, which
pollutes `$LASTEXITCODE`. The tests were passing the whole time.

Correct pattern — let cmd report the real exit code:

```
cmd /c "go test -race -cpu=$cpu -count=3 -timeout=60s . > out.txt 2>&1 & echo EXIT=%errorlevel%"
```

Rules:
- Do not conclude failure from `$LASTEXITCODE` alone in PowerShell. Corroborate with the
  `ok`/`FAIL` line, or use `cmd /c`.
- `-run` patterns containing `|` must be passed carefully. In a `cmd /c` string the pipe
  is interpreted by the shell, producing `'CopyOutABBA' is not recognized as an internal
  or external command`. In PowerShell, quote the pattern with double quotes and no
  leading `^`/`$` anchors:
  `go test -race -run "Test<Type>_(CopyInABBA|CopyOutABBA)" -count=10`
- Always delete scratch output files (`race*.txt`, `phase2_*.txt`) before finishing, and
  confirm with `git status --short`.

### 5.3 Test file naming

Follows `go-file-naming-conventions`:

```
zzzt_ + <file base name> + _0000000 + _test + .go
```

Next available number for `NumStrNumSymbolDto` is `_0003000_test.go`. Test-file extended
numbering (`_0001010_test.go`) differs from source-file extended numbering.

### 5.4 Loop style

All test loops use Go 1.22+ range form per `go-range-loops`:

```go
for iteration := range iterations { ... }
for i := range pool { ... }
for w := range numWorkers { wg.Add(1); go func(workerID int){...}(w) }
```

No C-style `for i := 0; i < n; i++` anywhere in test code.

### 5.5 Assertion strength depends on the type's state model

The `NumericSignType` pool test asserts enum-driven invariants (`isValid` must agree with
`signState`). `NumStrNumSymbolDto` has five independent booleans with no cross-field
invariant, so its pool test can only assert **getter/internal consistency**. That is a
weaker check and should be recorded as such in the after action report.

If a type genuinely has no invariant to assert, consider adding an `isValid` flag rather
than writing a vacuous assertion. This is a real design gap for `NumStrNumSymbolDto`.

### 5.6 Determinism

Seeded RNG per worker — `rand.New(rand.NewSource(int64(workerID + 1)))` — makes each
worker's operation sequence reproducible while keeping sequences distinct across workers.
Do not use a shared `*rand.Rand` across goroutines; it is not safe for concurrent use.

### 5.7 Deadlocks do not always produce a race-detector report

`-race` detects unsynchronized memory access. It does not detect deadlock. A deadlock
surfaces only as a hang, so the **deadline guard in the harness and the `-timeout` flag
are load-bearing**. Never rely on `-race` alone to catch a locking bug.

---

## 6. Checklist

- [ ] `gofmt -w .` then `gofmt -l .` reports zero files
- [ ] `go vet ./...` exits 0
- [ ] Phase-1 run captured; PASS/FAIL counted, not eyeballed
- [ ] All five tests present for the type
- [ ] ABBA tests pass at `-count=10`
- [ ] Pool test passes at `-count=10`
- [ ] Full suite passes `-race -count=10`
- [ ] GOMAXPROCS 1/2/4/8 all pass, exit codes confirmed via `cmd`
- [ ] **Lock ordering mutation-tested and tests observed to fail**
- [ ] Helper restored; `git diff --stat` clean for source
- [ ] Scratch output files deleted; `git status --short` reviewed
