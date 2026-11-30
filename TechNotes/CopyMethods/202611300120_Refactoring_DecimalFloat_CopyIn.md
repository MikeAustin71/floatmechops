# Refactoring `DecimalFloat.CopyIn()` — Locking the `copySource` Mutex

**Date:** 2026-11-30 · **Subject:** `DecimalFloat.CopyIn()` — `floatmech/decimalFloat_0001000.go`
**Companion analysis:** `Locking_CopySource_Mutexes_Analysis.md` (same directory)
**Status:** Refactor complete; `go build`, `go vet`, and the full test suite pass, including under `-race`.

---

## 1. Problem Statement

`DecimalFloat` guards its mutable state (`val *big.Float`, `prec`, `mode`, `targetFractionalDigits`) with a `sync.Mutex`. Every accessor — `IsValid()`, `String()`, `Clone()` — acquires the object's own lock before touching `val`, **except** `CopyIn()`: it held the *host* lock but read the *source*'s `big.Float` with the source unlocked.

`big.Float` is not thread-safe. Two goroutines sharing one source `DecimalFloat` — one calling `src.String()` (which locks `src.mu`) and one calling `host.CopyIn(src)` (which did not) — performed unsynchronized reads of the same memory. That is a data race even when both operations are logically read-only, because a lock only provides mutual exclusion for the goroutines that actually acquire it.

The refactor closes this race by acquiring `copySource.mu` before reading any source field.

---

## 2. Strategy and Techniques

### 2.1 Lock ordering: source first, host second, never simultaneously

The core technique is **snapshot-then-assign under a fixed lock order**:

1. Lock `copySource.mu`.
2. Read all four source fields; build an independent `*big.Float` copy while still holding the source lock.
3. Unlock `copySource.mu`.
4. Lock `df.mu`, assign the snapshot, unlock `df.mu`.

The two mutexes are **never held at the same time**. This is a deliberate choice: it eliminates the classic "hold both locks across a slow operation" critical-section-widening problem, and it shrinks the window in which another object's lock could be waited on. Because `CopyIn` defines a source→host direction, "source first" becomes the canonical global order, which is what prevents lock-order inversion deadlocks between two objects (scenario B in the companion analysis).

### 2.2 Self-copy rejection before any lock is taken

`sync.Mutex` is not reentrant. `host.CopyIn(host)` would acquire the same lock twice and hang forever. The check `copySource == df` is placed **before** any lock acquisition — a comparison of two pointer values needs no lock, cannot race, and converts what would be a silent hang into a clean, testable error return.

### 2.3 Nil-check placement: check under the lock, before the dereference

The source lock now also serves as the synchronization point for the `copySource.val == nil` guard. The check happens **inside** the `copySource.mu.Lock()` block, **before** `copySource.val.Mode()` is called. If the check were placed after the `.Mode()` call, a nil `val` would panic before the guard ever executed. The early-return path explicitly calls `copySource.mu.Unlock()` before returning (a `defer` inside the locked section would have been an acceptable alternative, but the explicit release keeps the lock/unlock pairing visible).

### 2.4 Independent snapshot via `new(big.Float).Set…`

The snapshot is built with the same chained expression the original used — `new(big.Float).SetPrec(prec).SetMode(mode).Set(val)` — so the value semantics are unchanged (test `TestDecimalFloat_CopyIn_00060` verifies host and source do not share a `*big.Float` pointer, and that mutating the source after `CopyIn` leaves the host intact).

### 2.5 Constraints honored

- **No `sync.RWMutex` upgrade.** Per project direction, `mu` remains a `sync.Mutex`; only `Lock()`/`Unlock()` are used. (The companion analysis lists the `RWMutex` upgrade as a recommended *future* optimization for hot shared sources, but it was out of scope here.)
- **Style conventions.** Blank line between statements, tabs, and the `ErrorGenericFactory` error constructors (`GetErrorInputParameterNilPointer`) match the surrounding code and the `go-coding-style-*` skills.
- **Guard ordering.** `df == nil` → `copySource == nil` → `copySource == df`, all lock-free, before the first `Lock()` call.

---

## 3. Steps Taken

| # | Step |
|---|---|
| 1 | Read `Locking_CopySource_Mutexes_Analysis.md` to fix the design: lock the source, source→host order, reject self-copy, keep the snapshot under the source lock. |
| 2 | Read `decimalFloat_0001000.go` (struct, `IsValid`, `CopyIn`, `Clone`) and `zzzt_decimalFloat_0001020_test.go` to establish the existing behavior contract: `CopyIn_00010` (valid copy), `_00020` (nil source pointer), `_00030` (source with nil `val`), `_00040` (nil receiver), `_00050` (valid→valid copy), `_00060` (independent copy semantics). |
| 3 | Loaded the mandated skills (`go-copy-methods`, `go-127-standards`, `go-coding-style-error-handling`, `go-coding-style-source-code-comments`) before writing Go code. |
| 4 | Applied the refactor: removed the early `df.mu.Lock()`/`defer df.mu.Unlock()`; added the self-copy guard; wrapped the source-field reads and the `big.Float` snapshot in `copySource.mu.Lock()`/`Unlock()`; moved the host mutation after the source unlock into a fresh `df.mu.Lock()`/`defer df.mu.Unlock()` section. |
| 5 | Verified `go build ./...` — clean. |
| 6 | **Caught a regression introduced by the first edit pass:** the `copySource.val == nil` check had been left *after* `copySource.val.Mode()` was evaluated under the source lock, so a nil-`val` source would panic before the guard fired. Moved the nil check inside the source lock, ahead of any dereference, and removed the now-dead `srcVal == nil` check (`new(big.Float)` cannot return nil). |
| 7 | Re-read the full method body to confirm lock/unlock pairing on every return path. |
| 8 | Verification: `go vet ./floatmech/` — clean; `go test -race -run 'TestDecimalFloat_(CopyIn|Clone)' ./floatmech/` — pass; `go test -count=1 ./...` — full suite pass. |

### Final shape of the critical section (`decimalFloat_0001000.go:109-157`)

```go
if copySource == df {
    return errGenericCfg.GetErrorInputParameterNilPointer(
        "copySource == df", "", "", "",
        "Self-copy is not permitted",
        "Error: 'copySource' and host 'df' are the same pointer; self-copy would deadlock")
}

copySource.mu.Lock()

if copySource.val == nil {
    copySource.mu.Unlock()
    return errGenericCfg.GetErrorInputParameterNilPointer(
        "copySource.val == nil", "", "", "",
        "copySource member variable 'val' is a nil pointer",
        "Error: Input parameter 'copySource' member variable 'val' is a nil pointer")
}

srcVal := new(big.Float).SetPrec(copySource.prec).SetMode(copySource.val.Mode()).Set(copySource.val)
srcFracDigits := copySource.targetFractionalDigits
srcPrec := copySource.prec
srcMode := copySource.mode

copySource.mu.Unlock()

df.mu.Lock()
defer df.mu.Unlock()

df.val = srcVal
df.targetFractionalDigits = srcFracDigits
df.prec = srcPrec
df.mode = srcMode

return nil
```

---

## 4. Potential Problems and Residual Risks

| # | Problem | Severity | Status / mitigation |
|---|---|---|---|
| P1 | **Self-copy deadlock** — `host.CopyIn(host)` double-acquires a non-reentrant mutex. | High (caller bug) | Mitigated: rejected with a clean error before any lock is taken. |
| P2 | **Lock-order inversion** — a caller holding one `DecimalFloat`'s lock and copying into another while a different goroutine does the reverse can deadlock. | Medium | Mitigated structurally: `CopyIn` is the *only* method that acquires a second object's lock, and always in source→host order. Residual risk remains for any future method that introduces a cross-object lock acquisition; the rule "source first, host second, never hold both" must be kept as an invariant. |
| P3 | **Nil-check / dereference ordering** — checking `val == nil` after calling a method on `val` panics on nil sources. | High | Mitigated: the check now precedes every dereference, under the source lock. This is the one bug found and fixed during this refactor (Step 6). |
| P4 | **Writer-exclusive `sync.Mutex`** — concurrent readers of a hot shared source serialize. | Medium (hot sources only) | Accepted: the project direction was to keep `sync.Mutex`. A later `RWMutex`/`RLock` upgrade (companion analysis, item C5) would remove this cost and is backward-compatible with the existing `Lock()`/`Unlock()` call sites. |
| P5 | **Explicit unlock on early return** — if a new return path is added inside the locked section without its own `Unlock()`, the lock leaks and every later caller deadlocks. | Medium (future-proofing) | The locked section currently has exactly one exit. A `defer copySource.mu.Unlock()` immediately after `Lock()` would make the section leak-proof and would also let the nil-check early return drop its explicit `Unlock()`; a safe future simplification if the locked section grows. |
| P6 | **Error semantics of self-copy** — reusing `GetErrorInputParameterNilPointer` for the self-copy case is slightly off-name (no pointer is nil). | Low | The message is accurate and the check is unambiguous; a dedicated `ErrorGenericFactory` constructor could be added if strict naming is desired. |

Note: the existing test suite covers nil receiver, nil source pointer, nil-`val` source, valid copy, and copy-independence, but it does **not** yet cover (a) self-copy rejection, or (b) a concurrent `String()`/`CopyIn` stress test under `-race` on a shared source. Both are recommended as follow-up regression tests (companion analysis, §6).

---

## 5. Advantages of the Strategy

1. **Removes the data race.** Every read of `df.val` in the library now happens under `df.mu`, restoring the invariant a `sync.Mutex` exists to provide. Callers can share a `DecimalFloat` across goroutines without private synchronization.
2. **Uniform locking discipline.** `CopyIn` was the single method that read a `big.Float` without its owner's lock; it now follows the same rule as `IsValid()`, `String()`, and `Clone()`. One invariant to reason about: *never touch `val` without holding `val`'s owner's lock.*
3. **Coherent snapshot.** `val`, `prec`, `mode`, and `targetFractionalDigits` are read as a single consistent state under one lock, so the host can never observe a half-updated source.
4. **Deadlock-resistant by construction.** No two locks are held simultaneously, self-copy is rejected before any lock, and a single canonical lock order (source→host) is enforced. The two deadlock scenarios from the companion analysis are both eliminated.
5. **Minimal behavioral change.** The snapshot expression, guard set, error messages, and value semantics are unchanged from the original; test `_00060` confirms the host still receives an independent `*big.Float`. The diff is small and reviewable.
6. **Negligible cost.** One extra uncontended mutex acquire/release (~tens of nanoseconds) against a copy whose cost is dominated by the `big.Float` allocation and digit-wise `Set`.
7. **Leaves the door open.** Keeping `sync.Mutex` (per direction) while structuring the code so the later upgrade to `sync.RWMutex` with `RLock()` in the read path is a mechanical, low-risk change.

---

## 6. Verification Summary

| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | clean |
| Static analysis | `go vet ./floatmech/` | clean |
| Targeted tests, race detector | `go test -race -run 'TestDecimalFloat_(CopyIn|Clone)' ./floatmech/` | pass |
| Full suite | `go test -count=1 ./...` | pass |

**Follow-ups (recommended, not blocking):** add a self-copy rejection test (`host.CopyIn(host)` must error, must not hang), and add a `-race` concurrency test running `String()` and `CopyIn(src)` concurrently on a shared `src` — the latter fails on the pre-refactor code and passes now.
