# ============================================================
# Go Test Results Summary
# File: GoTestSummary.ps1
# ============================================================

# Input file
$TestFile = "D:\GoProjects\MikeAustin71\floatmechops\floatmech\zzzzz_tests.txt"

# Output file
$OutputFile = "D:\GoProjects\MikeAustin71\floatmechops\floatmech\zzzzz_test_summary.txt"

# Run Test Command
$TestRun = "go test -v D:\GoProjects\MikeAustin71\floatmechops\floatmech"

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

$TestRunResults = Get-Content $TestRun

# Display results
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
Get-Date | Out-File -FilePath $OutputFile
$TestRunResults | Out-File -FilePath $OutputFile -Append
Get-Date | Out-File -FilePath $OutputFile -Append
$Summary | Out-File -FilePath $OutputFile -Append

