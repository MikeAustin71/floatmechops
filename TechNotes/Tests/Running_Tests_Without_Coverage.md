

# Running Tests Without Coverage - Version 0030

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



## Run Tests Without Coverage and Summary Report with ***powershell*** Script

Execute this PowerShell Script:

```bash
D:\GoProjects\MikeAustin71\floatmechops\TechNotes\Tests\Monitoring\GoTestSummary.ps1
```

### Step-1 Change Directory To:

```bash
D:\GoProjects\MikeAustin71\floatmechops\TechNotes\Tests\Monitoring\
```

### Step-2 Execute the ***powershell*** Script

```bash
.\GoTestSummary.ps1
```

### Step-3 Review the Two Output Text Files

#### **`zzzzz_tests.txt`** - Raw Test Results

**`zzzzz_tests.txt`** Contains raw test output produced by the ***go*** command **`go test -v`**

```bash
D:\GoProjects\MikeAustin71\floatmechops\floatmech\zzzzz_tests.txt
```



#### **`zzzzz_test_summary.txt`** - Raw Test Results + Summary Pass/Fail Statistics

**`zzzzz_test_summary.txt`** Contains all the raw test result data from **`zzzzz_tests.txt`** plus a summary analysis of Pass/Fail statistics as shown below:

```bash
D:\GoProjects\MikeAustin71\floatmechops\floatmech\zzzzz_test_summary.txt

-------------------------------------------
Example Pass/Fail Output
-------------------------------------------

========================================
 GO TEST RESULTS SUMMARY
========================================
RUNS           : 377
PASS           : 377
FAIL           : 0
----------------------------------------
TOTAL PASS/FAIL: 377
Go Exit Code   : 0
========================================
```

