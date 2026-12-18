[TOC]

# Line Endings Problem: Initial Fix Plan



## Background

These are procedures which should be followed in the low level repository branch to initially fix the ***gofmt*** Line Endings Problem.

## Final Step-by-Step Implementation Procedure

*(Commands are formatted one per line so they run cleanly in PowerShell 5.1, PowerShell 7, CMD, Git Bash, and JetBrains Terminal.)*

#### Step 0 — Pre-Flight Checks & Safety

1. Save all files, close open editor tabs in JetBrains (or close the project window briefly), and pause any running Kilo agent tasks.

2. Switch to your target lower-tier branch, sync with GitHub, and verify a clean working tree:

   ```powershell
   git switch <branch-name>
   git pull --ff-only origin <branch-name>
   git status
   ```

   **Stop here if `git status` shows uncommitted changes.** Commit, stash, or discard them before proceeding.

---

#### Step 1 — Record Baseline Formatting Errors

Run `gofmt` and optionally inspect Git's current line-ending state:

```powershell
gofmt -l .
git ls-files --eol
```

Save or note the list of `.go` files reported by `gofmt -l .`.

---

#### Step 2 — Create `.gitattributes` at the Repository Root

Create `.gitattributes` encoded as **UTF-8 (without BOM)** with **LF** line endings:

```ini
# ===========================================================
# Line ending normalization policy for <REPOSITORY_NAME>
# ===========================================================

# Default: store LF in the repository, check out with LF.
# Overrides core.autocrlf on every machine that clones.
* text=auto eol=lf

# Go source is the project's primary artifact. Pin LF
# explicitly so gofmt -l . works as a reliable gate.
*.go text eol=lf

# Go module and tooling files
go.mod  text eol=lf
go.sum  text eol=lf

# Documentation and configuration
*.md    text eol=lf
*.json  text eol=lf
*.yml   text eol=lf
*.yaml  text eol=lf
*.txt   text eol=lf

# Windows batch scripts (uncomment only if this repo uses them)
# *.bat   text eol=crlf
# *.cmd   text eol=crlf

# Deliberate CRLF/byte-exact test fixtures (uncomment only if needed)
# **/testdata/** -text

# Never convert binary artifacts
*.exe   binary
*.dll   binary
*.zip   binary
*.gz    binary
```

---

#### Step 3 — Create `.editorconfig` at the Repository Root

Create `.editorconfig` encoded as **UTF-8 (without BOM)** with **LF** line endings:

```ini
# ===========================================================
# .editorconfig policy for <REPOSITORY_NAME>
# ===========================================================
# https://editorconfig.org
root = true

# Baseline defaults (aligned with .gitattributes)
[*]
charset = utf-8
end_of_line = lf
indent_style = space
indent_size = 4
insert_final_newline = true
trim_trailing_whitespace = true

# Go source and module files (aligned with gofmt)
[*.go]
indent_style = tab
indent_size = 2
tab_width = 2

[{go.mod,go.sum}]
indent_style = tab
indent_size = 2
tab_width = 2

# Makefiles require tabs
[Makefile]
indent_style = tab

# YAML and JSON
[*.{yml,yaml,json}]
indent_size = 2

# Markdown: preserve intentional trailing double-spaces
[*.md]
trim_trailing_whitespace = false

# Golden test fixtures: do not auto-modify whitespace/EOF on save
[**/testdata/**]
end_of_line = unset
trim_trailing_whitespace = unset
insert_final_newline = unset
```

---

#### Step 4 — Commit Policy Files Locally

Commit `.gitattributes` and `.editorconfig` to your local branch (do **not** push yet):

```powershell
git add .gitattributes .editorconfig
git commit -m "chore: add .gitattributes and .editorconfig for LF normalization"
```

---

#### Step 5 — Renormalize Stored Git Blobs (and Commit if Needed)

Re-evaluate all tracked files against `.gitattributes`:

```powershell
git add --renormalize .
git status
```

- **If `git status` shows `nothing to commit, working tree clean`:** All blobs in Git were already stored as LF. Proceed to Step 6.

- **If `git status` lists modified files:** Those files had CRLF blobs stored in Git. **Commit them now before Step 6**:

  ```powershell
  git commit -m "chore: renormalize existing repository blobs to LF"
  ```

---

#### Step 6 — Force a Clean Working-Tree Checkout

Rewrite all tracked files on disk using the committed `.gitattributes` policy:

```powershell
git rm --cached -r .
git reset --hard
```

---

#### Step 7 — Verify Remaining Formatting & EOL Status

Check both Go formatting and Git EOL tracking:

```powershell
gofmt -l .
git ls-files --eol
```

- Compare `gofmt -l .` against your Step 1 baseline. Any files still listed have **genuine Go formatting defects** (not line-ending errors).
- In `git ls-files --eol`, confirm text files show `i/lf` and `w/lf` (single-line files without a trailing newline show `none`, and binaries show `-text`).

---

#### Step 8 — Fix Remaining Go Formatting Defects (If Any)

If Step 7 returned `0` files, skip to Step 9. Otherwise, fix the remaining files and re-verify:

```powershell
gofmt -w .
gofmt -l .
```

Confirm `gofmt -l .` now returns **0 files**.

*(If you modified `.go` files in this step, run `git status`, `git diff`, and `go test ./...` to confirm everything builds and passes.)*

---

#### Step 9 — Commit Remaining Fixes (If Any) and Push to GitHub

Check whether Step 8 produced any changes:

```powershell
git status
```

- **If `git status` shows modified `.go` files from Step 8**, stage and commit them: (See [**`git add -u` Command**](# Command `git add -u`))

  ```powershell
  # Note: **`git add -u`** Stages modified and deleted files.
  # It ignores new files. 
  git add -u
  
  git commit -m "style: fix remaining gofmt formatting issues"
  ```

   

- **Push all verified commits to the remote branch:**

  ```powershell
  git push origin <branch-name>
  ```

---

### Post-Fix Tip for Kilo Repositories

If Kilo will be editing this repository, consider adding a root **`AGENTS.md`** instructing the agent to write files using **LF (`\n`)** and run `gofmt -w` on edited `.go` files, since Kilo's file-write tools do not automatically read `.editorconfig`. (Once `.gitattributes` is in place, `gofmt -l .` and Git will also catch any slip before commit.)

#### [See Notes_0010_Line_Endings_Initial_Fix_Plan.md](D:\Programming\Git\Git_Attributes_Line_Endings\Research\Operations_Plan\0010_Line_Endings_Initial_Fix_Plan\Notes_0010_Line_Endings_Initial_Fix_Plan.md)



# Reference Notes



## Command `git add -u`

The `-u` (short for `--update`) flag tells Git to stage **only modifications and deletions to files it is already tracking**, while completely ignoring brand-new, untracked files.

What `git add -u` Does

- **Stages modified files:** Any changes you made to existing files in your repository are added to the staging area.
- **Stages deleted files:** If you deleted a tracked file from your project folder, Git stages that deletion.
- **Ignores new files:** Any newly created files that have never been committed to Git are left untouched in your working directory.

*(Note: Typing `git add "-u"` with quotation marks works, though it is standard practice to type it without quotes as `git add -u`.)*

Quick Comparison of `git add` Flags

Because it is easy to mix up staging flags, here is how `-u` compares to other common options:

| Command      | New Files (Untracked) | Modified Files | Deleted Files | Scope                                 |
| ------------ | --------------------- | -------------- | ------------- | ------------------------------------- |
| `git add -u` | Ignored               | Staged         | Staged        | Entire repository (or specified path) |
| `git add .`  | Staged                | Staged         | Staged        | Current directory and subdirectories  |
| `git add -A` | Staged                | Staged         | Staged        | Entire repository                     |

When to Use It

Use `git add -u` when you want to quickly commit updates to your existing codebase without accidentally sweeping in temporary notes, local config files, or unfinished new files you aren't ready to track yet.

If you're trying to stage specific changes or clean up your working directory, let me know your **current repository state** or **what you want to commit**, and I can give you the exact Git commands to use.