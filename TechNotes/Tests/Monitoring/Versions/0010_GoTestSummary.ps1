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
