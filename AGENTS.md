<!-- AGENTS.md at project root -->

# Project Workspace Rules

## **Filesystem Boundary** 

- Never create, modify, or delete files outside the active project root directory. Do not write temporary files to `%TEMP%` or `AppData`.
- To Create temporary files -> load skill `go-coding-style-temporary-files`

## Skill Routing
- **Go (`.go` / `go.mod`) tasks**: Load skill `go-127-standards` before writing or refactoring Go code.
- **Go `math` or `math/big` tasks**: Load skill `go-math-packages` when importing or using the `math` or `math/big` packages.

## Skill Triggers

-- Creating, writing, modifying or reviewing ***go*** custom types or methods  -> load skill `go-coding-style-custom-types-and-methods`

-- Creating, writing, modifying or reviewing ***go*** enumerations (a.k.a. ***enums***) -> load skill `go-coding-style-enumerations`

-- Creating, writing, modifying or reviewing ***go*** error handling operations -> load skill `go-coding-style-error-handling` 

-- Creating, writing, modifying or reviewing ***go*** functions, methods, types, interfaces or packages -> load skill `go-coding-style-source-code-comments`

-- Creating, writing, modifying or reviewing project file names or directory locations or creating ***go*** project directory structures -> load skill `go-project-structure`

-- Creating, writing, modifying or reviewing directories and/or files in the project directory  -> load skill `go-file-naming-conventions`

-- Creating, writing, modifying or reviewing ***go*** stand alone functions -> load skill `go-coding-style-stand-alone-functions`

-- Creating, writing, modifying or reviewing ***go*** 'copy' methods **CloneNoError()**, **CloneOnError()**, **CopyIn()** and **CopyOut()** -> load skill `go-copy-methods`

-- Creating, writing, modifying or reviewing ***go*** 'validation' methods ***IsValid()***, ***IsValidNoError()***, ***IsValidOnError()*** -> load skill `go-isvalid-methods`

-- Creating, writing, modifying or reviewing temporary files, temporary directories, TEMP files or TEMP directories -> load skill `go-coding-style-temporary-files`

-- Creating, writing, modifying or reviewing ***go*** tests functions or test files -> load skill `go-coding-test-guidelines`

 -- Creating, writing, modifying or reviewing or executing ***python*** scripts -> load skill `python-operations`





