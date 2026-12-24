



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

```text
On windows, in my go programming projects I typically run tests without coverage as follows:
                            go test -v > zzzzz_tests.txt
This allows me to store or record test results in a text file. 
What would be the simplest way to add a line, either at the top of the file or at the bottom of the file showing a datetime stamp when the tests were run?
````

Mike, the simplest approach depends on whether you're running your tests from **Windows PowerShell** or **Command Prompt (CMD)**.

Both can accomplish this with a single command.

## Option 1: PowerShell (Recommended)

To put the timestamp **at the top** of your test results:

```powershell
Get-Date | Out-File zzzzz_tests.txt; go test -v | Out-File zzzzz_tests.txt -Append
````


To put the timestamp **at the bottom**:

```powershell
go test -v | Out-File zzzzz_tests.txt; Get-Date | Out-File zzzzz_tests.txt -Append
````

## Option 2: Windows Command Prompt (CMD)

To put the timestamp **at the top**:

```cmd
echo %date% %time% > zzzzz_tests.txt & go test -v >> zzzzz_tests.txt
````

To put the timestamp **at the bottom**:

```cmd
go test -v > zzzzz_tests.txt & echo %date% %time% >> zzzzz_tests.txt
````

## My Recommendation

Since you already use:

```text
go test -v > zzzzz_tests.txt
````

If you're working in **CMD**, I'd recommend:

```cmd
echo %date% %time% > zzzzz_tests.txt & go test -v >> zzzzz_tests.txt
````

Your output would look something like:

```text
Thu 12/24/2026 01:15:32.45
=== RUN   TestAddition
--- PASS: TestAddition (0.00s)
=== RUN   TestSubtraction
--- PASS: TestSubtraction (0.00s)
PASS
ok      example.com/mypackage    0.005s
````

## Capturing Errors as Well as Test Output

**One additional suggestion:** If you want to capture errors as well as normal test output, add `2>&1` to the `go test` command.

For CMD:

```cmd
echo %date% %time% > zzzzz_tests.txt & go test -v >> zzzzz_tests.txt 2>&1
````

This ensures that both standard output and standard error are recorded in your test log.



# Adding Start and End Timestamps to Go Test Results Using PowerShell

Using **PowerShell**, you can put a timestamp at both the beginning and end of your test results with one command:

```powershell
Get-Date | Out-File zzzzz_tests.txt; go test -v | Out-File zzzzz_tests.txt -Append; Get-Date | Out-File zzzzz_tests.txt -Append
````

## Example Output

```text
Thursday, December 24, 2026 1:15:32 AM

=== RUN   TestAddition
--- PASS: TestAddition (0.00s)
=== RUN   TestSubtraction
--- PASS: TestSubtraction (0.00s)
PASS
ok      example.com/mypackage    0.005s

Thursday, December 24, 2026 1:15:34 AM
````

## Optional: Include Standard Error

To capture both normal test output and error messages:

```powershell
Get-Date | Out-File zzzzz_tests.txt; go test -v 2>&1 | Out-File zzzzz_tests.txt -Append; Get-Date | Out-File zzzzz_tests.txt -Append
````

**My recommendation:** Use the second version. It records the test start time, all test output (including errors), and the completion time.

The difference between the two timestamps also lets you determine approximately how long the entire test run took.



# PowerShell Script: Go Test Results Summary

## 1. Objective

Create a PowerShell script that reads the Go test results file:

```text
zzzzz_tests.txt
````

The script will count:

1. **RUN**: Number of test executions.
2. **PASS**: Number of successful test scenarios.
3. **FAIL**: Number of failed test scenarios.
4. **TOTAL**: Combined number of PASS and FAIL results.

The script will display these statistics in the PowerShell terminal.

## 2. PowerShell Script (Corrected Version 2.0)

Save the following script as:

```text
GoTestSummary.ps1
````

````powershell
# ============================================================
# Go Test Results Summary
# File: GoTestSummary.ps1
# ============================================================

# Input file
$TestFile = "D:\GoProjects\MikeAustin71\floatmechops\floatmech\zzzzz_tests.txt"

# Verify the file exists
if (-not (Test-Path -LiteralPath $TestFile -PathType Leaf)) {
    Write-Error "Test results file not found: $TestFile"
    exit 1
}

# Read the test results
$TestResults = Get-Content -LiteralPath $TestFile

# Count test execution and result markers
$RunCount = @(
    $TestResults | Where-Object { $_ -match '^\s*=== RUN\s+' }
).Count

$PassCount = @(
    $TestResults | Where-Object { $_ -match '^\s*--- PASS:' }
).Count

$FailCount = @(
    $TestResults | Where-Object { $_ -match '^\s*--- FAIL:' }
).Count

# Calculate total test scenarios
$TotalCount = $PassCount + $FailCount

# Display results
Write-Output ""
Write-Output "========================================"
Write-Output "         GO TEST RESULTS SUMMARY"
Write-Output "========================================"
Write-Output ("RUNS           : {0}" -f $RunCount)
Write-Output ("PASS           : {0}" -f $PassCount)
Write-Output ("FAIL           : {0}" -f $FailCount)
Write-Output "----------------------------------------"
Write-Output ("TOTAL PASS/FAIL: {0}" -f $TotalCount)
Write-Output "========================================"
Write-Output ""

````



# Calculate Total test scenarios

```text
$TotalCount = $PassCount + $FailCount
```



# Display results

````text
Write-Host ""
Wri*e-Host "========================================"
Write-Host "         GO TEST RESULTS SUMMARY"
Write-Host "========================================"
Write-Host*("RUNS          : {0}" -f $RunCount)
Write-Host ("PASS          : {0}" -f $PassCount)
Write-Host ("FAIL          : {0}" -f $FailCount)
Write-Host "----------------------------------------"
Write*Host ("TOTAL PASS FAIL: {0}" -f $TotalCount
Write-Host "=====================*=================="
Write-Host ""
````

## 3. Example Input
Suppose `zzzzz_tests.txt` contains:

```text
Thursday December 24, 2026 1:15:32 AM

=== RUN   TestAddition
--- PASS TestAddition (0.00s)
=== RUN   TestSubtraction
--- PASS: TestSubtraction (0.00s)
=== RUN   Test Multiplication
--- PASS: TestMultiplicati*n (0.00s)
=== RUN*  TestDivision
--- FAIL: TestDivis*on (0.00s)
FAIL
exit status 1

Thursday, December 24, 2026 1:15:34 AM
````
## 4. Expected Output

Running the script produces:

```text
========================================
         GO TEST RESULTS SUMMARY 
========================================
RUNS          : 4
PASS          : 3
FAIL          : 1
----------------------------------------
TOTAL PASS/FAIL: 4
========================================```
````

## 5. Running the Script

Open PowerShell in the directory containing both file:

```text
GoTestSummary.ps1
zzzzz_tests.txt
````


Execute:

```powershell
.\GoTestSummary.ps1
````


Administrator privileges are not required.

If the script is blocked by PowerShell's execution policy, you can inspect the current policy with:

```powershell
Get-Execution Policy
````

## 6. Important Implementation Detail

### RUN Counter

The regular expsession:

```powershell
'^\===== RUN\s+'
````

aatches Go test execution markers such as:

```text
==== RUN   TestAddition
````

It does not count unrelated occurrences of the word `RUN`.

### PASS Counter
The expression:

```powershell
'^\s---- PASS:'
````

Matches

```text
--- PASS: TestAddition (0.00s)
````

It deliberately excludes the standalone Go package summary

```text
PASS
````

This prevents counting the overall package result as an additional text scenario.

### FAIL Counter

The expression:

```powershell
'^\s---- FAIL:'
````

Matches:

```text
--- FAIL: TestDivision (0.00s)
````

It deliberately excludes the standalone package summary:

```text
FAIL
````

### TOTAL Counter

The total is calculated as:

```powershell
$TotalCount = $PassCount + $FailCount
````

This represents the combined number of individual PASS and FAIL result markers.

## Important Note About Go Subtests

Go supports nested subtests using `t.Run()`.

For example:

```text
=== RUN   TestCalculation === RUN   TestCalculation/Addition
--- PASS: TestCalculation/Addition (0.00s)
=== RUN  TestCalculation/Subtraction
--- PASS: TestCalculation Subtraction (0.00s)
--- PASS: Test*alculation (0.00s)
````

The script counts:

```text
- RUNS: 3
- PASS: 3
- FAIL: 0
- TOTAL: 3
````

This is intentional because the script counts **individual** Go test output **markers**, including parent tests and subtests.

Consequently, TOTAL is not necessarily the number of distinct top-level test functions 

Also, a test that is skipped or interrupted may produce a RUN marker without a corresponding PASS or FAIL marker.

## 7. Recommendation
For your Go development workflow, I recommend keeping this script separate from the command that executes your tests.

Your workflow becomes

**Step 1: Execute tests and save results.**

```powershell
Get-Date | Out-File zzzzz_tests.txt; go test -v 2>& | Out-File zzzzz_tests.txt -Append; Get-Date | Out-File zzzzz_tests.txt -Append
````

**Step 2: Generate the test summary.**

```powershell
.\GoTestSummary.ps1
````

This keeps test execution and test-result analysis independent, making it easier to extend the reporting script later.

**Note:** This script assumes standard verbose output from `go test -v`. It counts RUN PASS, and FAIL markers, not unique test names, and does not include skipped tests in the PASS/FAIL total.

# Write Output to a specific file

You can direct `Write-Output` to a specific file in a specific directory using either `Out-File` or PowerShell's redirection operator (`>`).

## Option 1: Use Out-File (Recommended)

For example:

```bash
Write-Output "Test Results Summary" | Out-File "C:\GoProjects\TestReports\zzzzz_summary.txt"
```

This writes the text to the specified file.

To append additional lines:

```bash
Write-Output "RUNS: 125" | Out-File "C:\GoProjects\TestReports\zzzzz_summary.txt" -Append
```

**Important:** Without `-Append`, `Out-File` overwrites the existing file.

## Option 2: Use the Redirection Operator

You can also write directly to a file:

```bash
Write-Output "Test Results Summary" > "C:\GoProjects\TestReports\zzzzz_summary.txt"
```

To append:

```bash
Write-Output "RUNS: 125" >> "C:\GoProjects\TestReports\zzzzz_summary.txt"
```





## Option 3: Redirect Your Entire Script's Output

Since your `GoTestSummary.ps1` script already generates the summary, this is probably the cleanest solution.

First, ensure your script uses `Write-Output` instead of `Write-Host`.

Then execute:

```bash
.\GoTestSummary.ps1 | Out-File "C:\GoProjects\TestReports\zzzzz_summary.txt"
```

Or, to display the results in the terminal **and** save them to the file:

```bash
.\GoTestSummary.ps1 | Tee-Object -FilePath "C:\GoProjects\TestReports\zzzzz_summary.txt"
```



### My Recommendation

For your Go testing workflow, I recommend **Option 3 with `Tee-Object`**.

It provides both:

1. A visible summary in your PowerShell terminal.
2. A permanent text file containing the same summary.

**Note:** The destination directory must already exist. PowerShell can create the output file automatically, but `Out-File` and `Tee-Object` do not automatically create missing directories.



# Modification for ***ps1*** Script File

Yes, Mike! You can put that line inside your `.ps1` script, but there's a cleaner way to accomplish what you want.

Let me clarify.

## Option 1: Specify the Output File Inside Your Script (Recommended)

Since you want your `GoTestSummary.ps1` script to automatically save its results to a specific location, I recommend defining the output file near the beginning of the script.

For example:

```powershell
# Input file
$TestFile = "zzzzz_tests.txt"

# Output file
$OutputFile = "C:\GoProjects\TestReports\zzzzz_summary.txt"
```

Then, at the bottom of your script, replace the existing `Write-Output` statements with:



## Create the summary

```powershell
# Create the summary
$Summary = @(
    ""
    "========================================"
    "         GO TEST RESULTS SUMMARY"
    "========================================"
    ("RUNS           : {0}" -f $RunCount)
    ("PASS           : {0}" -f $PassCount)
    ("FAIL           : {0}" -f $FailCount)
    "----------------------------------------"
    ("TOTAL PASS/FAIL: {0}" -f $TotalCount)
    "========================================"
    ""
)

# Write summary to the specified file
$Summary | Out-File -FilePath $OutputFile

```



Now, whenever you execute:

```bash
.\GoTestSummary.ps1
```

The script automatically creates or overwrites:

```bash
C:\GoProjects\TestReports\zzzzz_summary.txt
```

You don't need to specify an output file on the command line.



## Option 2: Specify the Output File When Running the Script

Alternatively, you can keep your script unchanged, provided it uses `Write-Output`.

Run:

```bash
.\GoTestSummary.ps1 | Out-File "C:\GoProjects\TestReports\zzzzz_summary.txt"
```

This command belongs in the PowerShell terminal, not inside the script.



## My Recommendation

For your particular workflow, I recommend **Option 1**.

It gives you:

1. A permanent input filename.
2. A permanent output filename.
3. A single command to execute the analysis.
4. No need to remember redirection commands.

**One important detail:** The directory `C:\GoProjects\TestReports` must already exist.

You can also display the summary in the terminal while saving it to the file by replacing the final line with:

```powershell
$Summary | Tee-Object -FilePath $OutputFile
```

That would be my preferred implementation for your Go test reporting workflow.

# Consolidated Test Run

```powershell
# ============================================================
# Go Test Execution and Results Summary
# File: GoTestSummary.ps1
# ============================================================

# ------------------------------------------------------------
# File Paths
# ------------------------------------------------------------

$ProjectDir = "D:\GoProjects\MikeAustin71\floatmechops\floatmech"

$TestFile = Join-Path $ProjectDir "zzzzz_tests.txt"

$OutputFile = Join-Path $ProjectDir "zzzzz_test_summary.txt"


# ------------------------------------------------------------
# Execute Go Tests
# ------------------------------------------------------------

Write-Host "Executing Go tests..."

$StartTime = Get-Date

# Execute tests and capture standard output and errors
$TestRunResults = & go test -v $ProjectDir 2>&1

$EndTime = Get-Date

# Save test output
$TestRunResults | Out-File -FilePath $TestFile


# ------------------------------------------------------------
# Count Test Results
# ------------------------------------------------------------

$TestResults = Get-Content -LiteralPath $TestFile

$RunCount = @(
    $TestResults | Where-Object {
        $_ -match '^\s*=== RUN\s+'
    }
).Count

$PassCount = @(
    $TestResults | Where-Object {
        $_ -match '^\s*--- PASS:'
    }
).Count

$FailCount = @(
    $TestResults | Where-Object {
        $_ -match '^\s*--- FAIL:'
    }
).Count

$TotalCount = $PassCount + $FailCount


# ------------------------------------------------------------
# Build Summary Report
# ------------------------------------------------------------

$Summary = @(
    ""
    "========================================"
    "       GO TEST RESULTS SUMMARY"
    "========================================"
    ("RUNS           : {0}" -f $RunCount)
    ("PASS           : {0}" -f $PassCount)
    ("FAIL           : {0}" -f $FailCount)
    "----------------------------------------"
    ("TOTAL PASS/FAIL: {0}" -f $TotalCount)
    "========================================"
    ""
)


# ------------------------------------------------------------
# Write Final Report
# ------------------------------------------------------------

$Report = @(
    "GO TEST EXECUTION REPORT"
    ""
    "Start Time: $StartTime"
    ""
    $TestResults
    ""
    "End Time: $EndTime"
    ""
    $Summary
)

$Report | Out-File -FilePath $OutputFile


# ------------------------------------------------------------
# Display Summary in Terminal
# ------------------------------------------------------------

$Summary | ForEach-Object {
    Write-Host $_
}

Write-Host "Test execution completed."
Write-Host "Test results saved to: $TestFile"
Write-Host "Summary report saved to: $OutputFile"

```



# Code Explanation

The PowerShell statement is:

```powershell
$TestRunResults = & go test -v $ProjectDir 2>&1
```

This statement does four things:

1. Executes the Go test command.
2. Enables verbose test output.
3. Captures both standard output and standard error.
4. Stores the captured output in the PowerShell variable `$TestRunResults`.

## 1. `$TestRunResults =` (Variable Assignment)

```powershell
$TestRunResults =
```

The equals sign assigns the output produced by the command on the right to the variable on the left.

Unlike assigning a string:

```powershell
$TestRun = "go test -v"
```



PowerShell actually executes the command on the right-hand side of the assignment.

The resulting output is stored in `$TestRunResults`.

For example:

```powershell
$Result = Get-Date
```

Here, PowerShell executes `Get-Date` and stores the resulting date/time object in `$Result`.

Similarly:

```powershell
$TestRunResults = & go test -v $ProjectDir 2>&1
```

executes the Go tests and captures their output.



## 2. `&` (PowerShell Call Operator)

The ampersand (`&`) is PowerShell's call operator.

Its purpose is to execute a command, script, or executable.

For example:

```powershell
& "C:\Windows\System32\notepad.exe"
```

This launches Notepad.

In your script:

```powershell
& go test -v $ProjectDir
```

PowerShell executes the `go` executable and passes it three arguments:

- `test`: Tells Go to run tests.
- `-v`: Enables verbose output.
- `$ProjectDir`: Specifies the package directory to test.

Since `$ProjectDir` contains:

```powershell
D:\GoProjects\MikeAustin71\floatmechops\floatmech
```

PowerShell effectively executes:

```powershell
go test -v D:\GoProjects\MikeAustin71\floatmechops\floatmech
```

**Important:** The `&` is optional when calling an executable directly by name, as in `go test`. However, it is useful when executing commands through variables or quoted executable paths.

## 3. `2>&1` (Redirect Standard Error to Standard Output)

This is an important part of the statement.

Programs typically have separate output streams:

| Stream          | Number | Purpose               |
| --------------- | ------ | --------------------- |
| Standard output | 1      | Normal program output |
| Standard error  | 2      | Error messages        |

Normally:

```powershell
go test -v $ProjectDir
```

allows both streams to appear in the terminal.

However, when assigning output to a variable:

```powershell
$TestRunResults = go test -v $ProjectDir
```

PowerShell captures standard output, while standard error is not included in the variable.

Adding:

```powershell
2>&1
```

redirects stream 2 (standard error) into stream 1 (standard output).

This allows the assignment to capture both streams.

The syntax can be interpreted as:

```text
2  Standard error

\>  Redirect

&1  To standard output
```

Therefore:

```powershell
$TestRunResults = & go test -v $ProjectDir 2>&1
```

captures both normal test output and error messages.

**Technical note:** In Windows PowerShell 5.1, redirected native-command errors can be represented as PowerShell error records rather than ordinary strings. PowerShell 7 handles native-command output differently in some circumstances.



## 4. What Does `$TestRunResults` Contain?

After executing:

```powershell
$TestRunResults = & go test -v $ProjectDir 2>&1
```

the variable contains the output generated by the Go test command.

For example:

```bash
=== RUN  TestAddition

--- PASS: TestAddition (0.00s)

=== RUN  TestSubtraction

--- PASS: TestSubtraction (0.00s)

PASS

ok   example.com/mypackage  0.005s
```

PowerShell generally stores multiple output lines as an array of objects.

You can inspect the variable:

```powershell
$TestRunResults
```

Or save its contents:

```powershell
$TestRunResults | Out-File -FilePath $TestFile
```

This is exactly what your reporting script does.

## 5. Understanding the Complete Execution Flow

Your script contains:

```powershell
$StartTime = Get-Date

$TestRunResults = & go test -v $ProjectDir 2>&1

$EndTime = Get-Date
```

PowerShell executes these statements sequentially.

**Step 1:** Record the starting time.

**Step 2:** Execute the Go tests and capture their output.

PowerShell waits for the `go test` command to finish before continuing.

**Step 3:** Record the ending time.

This gives you timestamps surrounding the actual test execution.

You can also calculate elapsed time:

```powershell
$ElapsedTime = $EndTime - $StartTime
```

The result is a .NET `TimeSpan` object.

For example:

```powershell
Write-Host ("Elapsed Time: {0}" -f $ElapsedTime)
```



------

## 6. One Additional Improvement: Capture the Go Exit Code

There's one detail worth considering for your testing workflow.

Go returns an exit code indicating whether the command succeeded.

You can capture it immediately after running the tests:

```powershell
$TestRunResults = & go test -v $ProjectDir 2>&1

$GoExitCode = $LASTEXITCODE
```

Typically:

- `0`: The Go test command completed successfully.
- Nonzero: The command failed, potentially because tests failed, compilation failed, or another error occurred.

You could include the exit code in your summary:

```powershell
Write-Host ("Go Exit Code: {0}" -f $GoExitCode)
```

This is particularly useful because your RUN/PASS/FAIL counters only recognize test-result markers.

For example, a compilation failure may produce no RUN, PASS, or FAIL markers, but the Go exit code will still indicate failure.

------

### Bottom Line

The entire statement:



```powershell
$TestRunResults = & go test -v $ProjectDir 2>&1
```

means:

**"Execute Go's verbose test command against the specified project directory, combine standard output and standard error, and store the resulting output in `$TestRunResults`."**

It's a compact and useful PowerShell technique for executing external programs and capturing their output for further processing.
