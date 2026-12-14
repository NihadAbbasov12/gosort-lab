// Nihad Abbasov 251ADB076

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Student details in plain ASCII, with no spaces or underscores.
const (
	StudentName    = "Nihad"
	StudentSurname = "Abbasov"
	StudentID      = "251ADB076"
)

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	k := 0
	if n > 0 {
		// math.Sqrt works with floats, so start from its rounded-down value
		// and step up to the smallest k with k*k >= n. That k is exactly
		// ceil(sqrt(n)), with no float rounding errors.
		k = int(math.Sqrt(float64(n)))
		for k*k < n {
			k++
		}
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks and keeps the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.
// Every chunk is a new slice, so sorting a chunk never changes nums.
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		// k must be at least 1; return no chunks instead of crashing.
		return [][]int{}
	}
	// Every chunk gets base numbers, and the first extra chunks get one more.
	base := len(nums) / k
	extra := len(nums) % k

	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		chunk := make([]int, size)
		copy(chunk, nums[start:start+size])
		chunks[i] = chunk
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.
// a and b are only read, never changed.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	// Always take the smaller front element until one slice is used up.
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// One slice is used up; the rest of the other one is already sorted.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks (some may be empty, or there
// may be none) into one new sorted slice.
//
// Neighbouring slices are merged in pairs with MergeTwo, round after round,
// until one slice is left. Every round halves the number of slices, so each
// number is copied only about log2(k) times. (Merging the chunks one by one
// into a growing result also works, but copies the first numbers k times,
// which is slow for hundreds of thousands of numbers.)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		// Return a new slice, not the caller's chunk itself.
		return MergeTwo(chunks[0], nil)
	}
	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				// Odd one out: it is merged in the next round.
				next = append(next, chunks[i])
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn(chunk) for every chunk, each in its own goroutine,
// so all chunks are sorted at the same time. It returns only after every
// goroutine has finished. Each goroutine works on its own chunk, so no two
// goroutines write to the same memory.
//
// using the sync.WaitGroup pattern from section 6 of the assignment.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		// Count the goroutine before starting it.
		wg.Add(1)
		// The chunk is passed as an argument, so each goroutine gets its own.
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	// Block until every goroutine has called Done.
	wg.Wait()
}

// ConcurrentSort returns a sorted copy of nums: ChunkCount, SplitChunks,
// SortChunks with the given SortChunk, then MergeAll.
// nums itself does not change, because SplitChunks copies the numbers into
// new chunks and only those chunks are sorted.
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Spaces, tabs and \r
// around each line are removed and blank lines are skipped. On the first
// invalid line it returns an error such as: line 3: invalid integer "abc".
// Lines are counted from 1, blank lines included.
//
// using the strings/strconv/fmt hints from section 6 of the assignment.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		// TrimSpace removes spaces, tabs and the \r of Windows line endings.
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
