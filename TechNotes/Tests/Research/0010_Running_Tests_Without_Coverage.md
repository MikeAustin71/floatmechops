



# Running Tests Without Coverage for ***floatmech***



Open a command prompt in this directory (***floatmech***) and run the
following commands from the Command Line Interface (CLI).

## Test Execution WITHOUT Code Coverage

Run this in *floatmech* directory:

### Windows Command Without Coverage

  `go test -v > zzzzz_tests.txt`

### Linux Command Without Coverage

`go test -v | tee zzzzz_tests.txt`

This will generate test results in the *floatmech* 
directory which are stored in the text file, `zzzzz_tests.txt`.
This file is NOT committed to the source code repository.



## Output Text File: **`zzzzz_tests.txt`**



Test output is typically piped to output file **`zzzzz_tests.txt`**. This file will then preserve a record of ***passing*** and ***failing*** test until it is overwritten by the next test test run.





# Adding a Date/Time Stamp to Go Test Results on Windows

```
On windows, in my go programming projects I typically run tests without coverage as follows:
                            go test -v > zzzzz_tests.txt
This allows me to store or record test results in a text file. 
What would be the simplest way to add a line, either at the top of the file or at the bottom of the file showing a datetime stamp when the tests were run?
```

Mike, the simplest approach depends on whether you're running your tests from **Windows PowerShell** or **Command Prompt (CMD)**.

Both can accomplish this with a single command.

## Option 1: PowerShell (Recommended)

To put the timestamp **at the top** of your test results:

```powershell
Get-Date | Out-File zzzzz_tests.txt; go test -v | Out-File zzzzz_tests.txt -Append
```

To put the timestamp **at the bottom**:

```powershell
go test -v | Out-File zzzzz_tests.txt; Get-Date | Out-File zzzzz_tests.txt -Append
```

## Option 2: Windows Command Prompt (CMD)

To put the timestamp **at the top**:

```cmd
echo %date% %time% > zzzzz_tests.txt & go test -v >> zzzzz_tests.txt
```

To put the timestamp **at the bottom**:

```cmd
go test -v > zzzzz_tests.txt & echo %date% %time% >> zzzzz_tests.txt
```

## My Recommendation

Since you already use:

```text
go test -v > zzzzz_tests.txt
```

If you're working in **CMD**, I'd recommend:

```cmd
echo %date% %time% > zzzzz_tests.txt & go test -v >> zzzzz_tests.txt
```

Your output would look something like:

```text
Thu 12/24/2026 01:15:32.45
=== RUN   TestAddition
--- PASS: TestAddition (0.00s)
=== RUN   TestSubtraction
--- PASS: TestSubtraction (0.00s)
PASS
ok      example.com/mypackage    0.005s
```

## Capturing Errors as Well as Test Output

**One additional suggestion:** If you want to capture errors as well as normal test output, add `2>&1` to the `go test` command.

For CMD:

```cmd
echo %date% %time% > zzzzz_tests.txt & go test -v >> zzzzz_tests.txt 2>&1
```

This ensures that both standard output and standard error are recorded in your test log.



