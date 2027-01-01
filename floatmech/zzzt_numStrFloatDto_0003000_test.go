package floatmech

import (
	"sync"
	"testing"
)

// TestNumStrFloatDto_SetNumStrFloat_ConcurrentAccess tests that
// concurrent calls to NumStrFloatDto.SetNumStrFloat() on the same
// host object do not cause data races. Each writer goroutine parses
// a different floating point number string while other goroutines
// read state from the host.
func TestNumStrFloatDto_SetNumStrFloat_ConcurrentAccess(t *testing.T) {

	const numGoroutines = 50
	const iterations = 10

	nsFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	testStrings := []string{
		"12345.6789",
		"-12345.6789",
		"+12345.6789",
		"(12345.6789)",
		"-0.0",
		"+0.0",
		"0.0",
		"1.1",
		"-1.1",
		"0001234.0005678",
	}

	for i := range numGoroutines {

		go func(idx int) {
			defer wg.Done()

			for j := range iterations {

				testStr := testStrings[idx%len(testStrings)]
				err := nsFloatDto.SetNumStrFloat(testStr, ".", ",")

				if err != nil {
					t.Errorf("Goroutine %d, iteration %d: SetNumStrFloat() returned error: %v",
						idx, j, err)
					return
				}

				_ = nsFloatDto.IsValidNoError()
			}
		}(i)
	}

	wg.Wait()

	return
}

// TestNumStrFloatDto_SetNumStrFloat_MixedOperations tests concurrent
// read and write operations on the same NumStrFloatDto object. Writer
// goroutines reconfigure the host while reader goroutines inspect its
// state. The race detector flags any unsynchronized memory access.
func TestNumStrFloatDto_SetNumStrFloat_MixedOperations(t *testing.T) {

	const numGoroutines = 20
	const iterations = 20

	nsFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	var wg sync.WaitGroup
	wg.Add(numGoroutines * 2)

	writeStrings := []string{
		"12345.6789",
		"-12345.6789",
		"+12345.6789",
		"(12345.6789)",
		"0.0",
		"-0.0",
	}

	for i := range numGoroutines {

		go func(idx int) {
			defer wg.Done()

			for j := range iterations {

				testStr := writeStrings[idx%len(writeStrings)]
				err := nsFloatDto.SetNumStrFloat(testStr, ".", ",")

				if err != nil {
					t.Errorf("Writer goroutine %d, iteration %d: SetNumStrFloat() returned error: %v",
						idx, j, err)
					return
				}
			}
		}(i)
	}

	for range numGoroutines {

		go func() {
			defer wg.Done()

			for range iterations {

				_, _ = nsFloatDto.GetSignedFloatNumStr()
				_ = nsFloatDto.IsValidNoError()
				_, _ = nsFloatDto.ValueIsZero()
			}
		}()
	}

	wg.Wait()

	return
}
