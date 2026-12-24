# ============================================================
# Go Test Execution and Results Summary
# File: GoTestSummary.ps1
# Version: 0030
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

$GoExitCode = $LASTEXITCODE

$EndTime = Get-Date

$ElapsedTime = $EndTime - $StartTime

# Save test output
$StartTime | Out-File -FilePath $TestFile
$TestRunResults | Out-File -FilePath $TestFile -Append
$EndTime | Out-File -FilePath $TestFile -Append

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
    " GO TEST RESULTS SUMMARY"
    "========================================"
    ("RUNS           : {0}" -f $RunCount)
    ("PASS           : {0}" -f $PassCount)
    ("FAIL           : {0}" -f $FailCount)
    "----------------------------------------"
    ("TOTAL PASS/FAIL: {0}" -f $TotalCount)
    ("Go Exit Code   : {0}" -f $GoExitCode)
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
    ("Elapsed Time: {0}" -f $ElapsedTime)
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
