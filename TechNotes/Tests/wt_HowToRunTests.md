# Running Tests: floatmech

Open a command prompt in this directory (*strmech*) and run the
following commands.

## Test Execution WITHOUT Code Coverage
Run this in *strmech* directory:

### Windows Command Without Coverage
  `go test -v > zzzzz_tests.txt`

### Linux Command Without Coverage
`go test -v | tee zzzzz_tests.txt`

This will generate test results in the *strmech* 
directory which are stored in the text file, `zzzzz_tests.txt`. 

## Running Tests with code coverage

First pull down and install the `cover` package.

`go get golang.org/x/tools/cmd/cover`

Next, follow the test execution protocol.  

## Test Execution With Code Coverage
Run this in *strmech* directory:

### Windows Command With Coverage
`go test -cover -v > zzzzz_tests.txt`
`go test -cover -v --race > zzzzz_tests.txt`

### Linux Command With Coverage
`go test -cover -v | tee zzzzz_tests.txt`


## Cover Profile

Generate the code coverage detail. Run this command
in the *strmech* directory:

`go test -coverprofile=zzzzz_coverage.out`


The following provides for code coverage display in your
browser. Run this on the terminal command line and run it
in the *strmech* directory:

`go tool cover -html=zzzzz_coverage.out`

# Running Specialized Tests on floatmech

## Setup
Make sure you are in the directory:
    D:\GoProjects\MikeAustin71\floatmechops\floatmech

## Run These Tests

### 1. Verify no struct containing orderedMutex / sync.Mutex is ever copied by value
go vet ./...

### 2. Run with the race detector, bypassing test cache, repeated 10x, with a tight timeout
go test -race -count=10 -timeout=30s .

### 3. Stress across different GOMAXPROCS thread counts
go test -race -cpu=1 -count=3 -timeout=60s .
go test -race -cpu=2 -count=3 -timeout=60s .
go test -race -cpu=4 -count=3 -timeout=60s .
go test -race -cpu=8 -count=3 -timeout=60s .
# Mike ran these as well
go test -race -cpu=12 -count=3 -timeout=60s .
go test -race -cpu=16 -count=3 -timeout=60s .

### 3. Customized Tests

```go
go test -race -run '^TestNumericSignType_PairPoolNoDeadlockOrRace'
```
