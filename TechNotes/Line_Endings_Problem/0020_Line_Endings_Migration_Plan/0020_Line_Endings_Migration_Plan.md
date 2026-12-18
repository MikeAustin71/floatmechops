[TOC]

# Merging "Line Endings Fix" to Top Tier Repository Branches (***dev*** and ***main***)

### 1. Exact Step-by-Step Commands (`feature/buildBlk06` $\rightarrow$ `dev`)

*(Commands are written one per line so they work identically in Windows PowerShell 5.1, PowerShell 7, CMD, Git Bash, and JetBrains Terminal.)*

#### Step 1 — Pre-flight on `feature/buildBlk06`

1. **Pause Kilo and save/close files in JetBrains:** Save all open tabs and pause any Kilo tasks (closing the JetBrains project window briefly is even safer—see the IDE note at the bottom).

2. **Verify `feature/buildBlk06` is completely committed and clean:**

   ```powershell
   git status
   gofmt -l .
   ```

   - Ensure your `gofmt -w floatmech/decimalFloat_0004000.go` fix is **committed** (`nothing to commit, working tree clean`), and `gofmt -l .` prints nothing.

#### Step 2 — Switch to `dev` and Merge

3. **Switch to `dev` and sync with GitHub:**

   ```powershell
   git switch dev
   git pull --ff-only origin dev
   ```

   See [**`--ff-only`** Git Parameter Flag](#the---ff-only-git-parameter-flag)

   *(If `git switch dev` momentarily writes some files back as CRLF, that is expected—`dev` does not have `.gitattributes` yet until the next command.)*

4. **Merge `feature/buildBlk06` into `dev`:**

   ```powershell
   git merge -X renormalize feature/buildBlk06 -m "Merged feature/buildBlk06"
   ```

   See [**`-X renormalize`** Flag](#-x-renormalize-flag)

   *(If `dev` has no diverging commits, Git fast-forwards cleanly and `-X renormalize` is a harmless no-op. Use `git merge --no-ff -X renormalize feature/buildBlk06 -m "Merged feature/buildBlk06"` instead if your repo convention requires explicit merge commits.)*

#### Step 3 — Check for `dev`-Only CRLF Blobs & Refresh Working Tree

5. **Verify no `dev`-only files need blob renormalization:**

   ```powershell
   git add --renormalize .
   git status
   ```

   - **If `git status` shows `nothing to commit, working tree clean`:** All blobs on `dev` are already clean LF—proceed to substep 6.

   - **If `git status` lists modified files:** Some files on `dev` (not touched on `feature/buildBlk06`) had CRLF blobs stored in Git. Commit them now:

     ```powershell
     git commit -m "chore: renormalize line endings on dev"
     ```

6. **Force a clean working-tree checkout on `dev`:**

   ```powershell
   git rm --cached -r .
   git reset --hard
   ```

   This rewrites every tracked file on disk using the newly merged `.gitattributes` (`eol=lf`).

#### Step 4 — Verify & Push `dev`

7. **Confirm Go formatting and Git EOL status:**

   ```powershell
   gofmt -l .
   git ls-files --eol
   ```

   - `gofmt -l .` should return **0 files**. (If a `dev`-only `.go` file appears with a genuine formatting issue, run `gofmt -w <file>` and commit it.)
   - In `git ls-files --eol`, every `.go`, `.md`, `.json`, `.yml`, `.yaml`, `.txt`, `go.mod`, `go.sum`, `.gitattributes`, and `.editorconfig` file should show `i/lf` and `w/lf` (single-line files with no trailing newline show `none` instead of `lf`, and binaries show `-text`).

8. **Inspect commit history before pushing:**

   ```powershell
   git log --oneline -n 5 --decorate
   ```

   Confirm `(HEAD -> dev)` sits at the new top commit (your merge and any renormalization/formatting commits), while `(origin/dev)` still points to the older pre-merge commit. Nothing has been pushed to GitHub yet.

9. **Push `dev` to GitHub:**

   ```powershell
   git push origin dev
   ```

10. **Verify local `dev` and remote `origin/dev` match after pushing:**

    ```powershell
    git log --oneline -n 5 --decorate
    ```

    Confirm `(HEAD -> dev, origin/dev)` now sit together on the top commit.

---

### 2. Repeating Later for `main` (`dev` $\rightarrow$ `main`)

When you are ready to promote `dev` to `main`:

**If you merge locally:**

```powershell
git switch main
git pull --ff-only origin main
git merge -X renormalize dev
git add --renormalize .
git status
```

*(Commit if `git status` shows any `main`-only renormalized files, then:)*

```powershell
git rm --cached -r .
git reset --hard
gofmt -l .
git ls-files --eol
git log --oneline -n 5 --decorate
git push origin main
git log --oneline -n 5 --decorate
```

**If `main` requires a GitHub Pull Request:**

1. Open and merge a PR from `dev` $\rightarrow$ `main` on GitHub.

2. Refresh your local `main` working tree:

   ```powershell
   git switch main
   git pull --ff-only origin main
   git rm --cached -r .
   git reset --hard
   gofmt -l .
   ```

---

### Tips for Your Environment (JetBrains + Kilo + Other Branches)

- **Why pause JetBrains / Kilo during substep 6:** `git rm --cached -r .` temporarily removes every tracked file from the Git index right before `git reset --hard` restores them. If JetBrains is actively scanning Git status or holding open file buffers with CRLF, it can hit `.git/index.lock` contention or overwrite files back to CRLF on save. Closing the project window (or saving all files and pausing Kilo) for those two commands prevents that cleanly.
- **Preventing CRLF on brand-new files created by JetBrains or Kilo:** `.gitattributes` enforces LF when Git checks out or stages files, **not** when an editor/agent creates a brand-new uncommitted `.go` file on Windows. Ensure `.editorconfig` (`end_of_line = lf`), JetBrains **Line separator** (`Unix and macOS (\n)`), and your `AGENTS.md` agent rules are in place so new files start with LF immediately and `gofmt -l .` stays clean even before `git add`.
- **Any other existing local feature branches or clones:** Any branch created *after* this migration will inherit `.gitattributes` automatically. If you have any *older* branches or another local clone that pulls `dev`/`main`, run `git rm --cached -r .` followed by `git reset --hard` once on a clean working tree to flush stale CRLF files on disk.

---

## Resources

- [git-merge Documentation](https://git-scm.com/docs/git-merge)
- [git-pull Documentation](https://git-scm.com/docs/git-pull)
- [gitattributes Documentation](https://git-scm.com/docs/gitattributes)
- [git-ls-files Documentation](https://git-scm.com/docs/git-ls-files)
- [git-reset Documentation](https://git-scm.com/docs/git-reset)
- [git-log Documentation](https://git-scm.com/docs/git-log)

---

# The **`--ff-only`** Git Parameter Flag

The `--ff-only` **flag restricts `git pull` to fast-forward updates only**, aborting the operation if your local branch and the remote branch have diverged.

## How It Works

A `git pull` is a two-step process: `git fetch` (downloading changes from `origin/dev`) followed by integrating those changes into your local `dev` branch. The `--ff-only` flag strictly controls that second integration step:

- **When it succeeds (Fast-Forward):** Your local `dev` branch has no new commits that `origin/dev` doesn't already have. Git simply moves your local `dev` branch pointer forward to match the latest commit on `origin/dev`. No new merge commit is created, keeping your commit history completely linear.
- **When it aborts (Diverged History):** You have local commits on `dev` that haven't been pushed, *and* `origin/dev` has new commits you haven't pulled. Because Git cannot simply slide the pointer forward, it refuses to create an automatic merge commit and exits with a fatal error (`Not possible to fast-forward, aborting.`).

## Why Use It in Your Workflow

- **Prevents accidental merge commits:** Without `--ff-only`, pulling into a diverged branch either fails (in newer Git versions without a configured pull strategy) or automatically creates a messy "Merge branch 'dev' of..." commit.
- **Safe branch synchronization:** When switching to an integration branch like `dev` before merging a feature branch into it, `git pull --ff-only origin dev` guarantees your local `dev` is a clean, exact mirror of the remote before you start your merge.

## What to Do If It Aborts

If `--ff-only` aborts because your local `dev` has unpushed commits, you have two main ways to reconcile the branches manually:

1. **Rebase your local commits onto the remote changes:** `git pull --rebase origin dev`
2. **Explicitly allow a merge commit:** `git pull --no-ff origin dev`

---

# **`-X renormalize`** Flag

In the git command:

```powershell
git merge -X renormalize feature/buildBlk06
```

## What It Does (`-X renormalize`)

The `-X renormalize` **flag instructs Git to re-apply line-ending normalization rules to all files in memory before comparing and merging them**, preventing false merge conflicts caused by CRLF vs. LF mismatches.

## How It Works During a Merge

When merging `feature/buildBlk06` into your target branch, Git runs a three-way merge using three versions of each file:

1. **Base:** The common ancestor commit before the branches split.
2. **Ours:** Your current target branch (e.g., `dev` or `main`).
3. **Theirs:** The incoming `feature/buildBlk06` branch.

Normally, if a file in **Ours** or **Base** had `CRLF` (`\r\n`) endings committed into the repository history, and `feature/buildBlk06` introduces a `.gitattributes` policy that converts those files to `LF` (`\n`), Git sees every single line as modified. This triggers massive, unnecessary merge conflicts across untouched code.

Passing `-X renormalize` (a strategy option for Git's default `ort` merge engine) fixes this in three steps:

- **Virtual Checkout & Check-in:** Git takes all three versions (Base, Ours, and Theirs) in memory and runs them through your current `.gitattributes` and line-ending filters as if they were freshly checked out and re-added.
- **Clean Comparison:** Because all three versions now share identical `LF` line endings in memory, Git compares only the actual code changes.
- **Clean Merge Result:** The resulting merge commit stores the normalized `LF` endings cleanly without forcing you to manually resolve hundreds of whitespace-only conflicts.

## When You Need It vs. When You Don't

- **You need it** if the Git object database on `dev` or `main` ever had `CRLF` bytes actually committed into its history, or if other files were modified on both branches across a line-ending transition.
- **It acts as a safe no-op** if the Git object database on `dev` and `main` already stored `LF` bytes and only your Windows working tree had `CRLF` checkouts—meaning it is completely safe to include either way as insurance.

## Important Post-Merge Step on Windows

Because `-X renormalize` updates the **Git index and repository history** during the merge, it does not automatically rewrite pre-existing `CRLF` files sitting in your local Windows working directory if Git thinks they haven't changed. After running `git merge -X renormalize feature/buildBlk06`, refresh your working tree with:

```powershell
git rm --cached -r .
git reset --hard
```

This forces Git to re-checkout every file in your working directory using the newly merged `.gitattributes` rules so `gofmt -l .` immediately passes.