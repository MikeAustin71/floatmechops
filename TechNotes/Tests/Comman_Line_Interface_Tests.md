



# Command Line Interface Tests



# Running Specialized Tests on floatmech

## Setup

Make sure you are in the directory:
    D:\GoProjects\MikeAustin71\floatmechops\floatmech

## Run These Tests

### 1. Verify no struct containing ***orderedFloatMechMutex*** or ***sync.Mutex*** is ever copied by value. Run this command from the main ***go*** source code directory:

```bash
go vet ./...
```



### 2. Run with the race detector, bypassing test cache, repeated 10x, with a tight timeout

```bash
go test -race -count=10 -timeout=30s .
```



### 3. Stress across different GOMAXPROCS thread counts

Run these 4 commands separately from the main ***go*** source code directory.

##### Command No 1

```bash
go test -race -cpu=1 -count=3 -timeout=60s .
```

##### Command No 2

go test -race -cpu=2 -count=3 -timeout=60s .

##### Command No 3

go test -race -cpu=4 -count=3 -timeout=60s .

##### Command No. 4

go test -race -cpu=8 -count=3 -timeout=60s .



#### Only Run These When No AI or CPU Stress Operation is Running

Command No. 5

```bash
go test -race -cpu=12 -count=3 -timeout=60s .
```

Command No. 6

```bash
go test -race -cpu=14 -count=3 -timeout=60s .
```



### 4. NumericSignType Tests

#### Deadlock Test

```go
go test -race -run '^TestNumericSignType_PairPoolNoDeadlockOrRace'
```



### Initial Race Test

```bash
go test -race -run '^TestNumericSignType_(CopyInABBA|CopyOutABBA|MixedCopyABBA|SelfCopyConcurrent)$' -count=1 -timeout=180s
```

Once successful, increase the repetition count. See below...



### Repeated Race Test

```bash
go test -race -run '^TestNumericSignType_(CopyInABBA|CopyOutABBA|MixedCopyABBA|SelfCopyConcurrent)$' -count=10 -timeout=600s
```

