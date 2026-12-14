// Bekhzod Khudoyarov 251ADB066
// Resources used: Gemini Pro for learning complicated function algorithms. Chat: https://share.gemini.google/l24ZAFOqN62i

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Bekhzod"
	StudentSurname = "Khudoyarov"
	StudentID      = "251ADB066"
)

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	k := 4
	for k*k < n {
		k++
	}
	return k
}

// SplitChunks splits nums into exactly k chunks in the original order.
// The chunks share memory with nums. Chat: https://share.gemini.google/l24ZAFOqN62i
func SplitChunks(nums []int, k int) [][]int {
	size := len(nums) / k
	extra := len(nums) % k // the first extra chunks get one more number

	chunks := make([][]int, k)
	start := 0
	for i := range chunks {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice.
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	// One slice is used up, so the rest of the other is already in order.
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.
// Link: https://share.gemini.google/l24ZAFOqN62i
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil) // returns a copy
	}
	// Merge each half separately. Adding chunks to one growing result would
	// copy the early numbers again for every chunk.
	mid := len(chunks) / 2
	return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
}

// SortChunks calls sortFn on every chunk, each in its own goroutine, and
// returns when all of them have finished.
// Link: https://share.gemini.google/l24ZAFOqN62i
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before the goroutine starts, or Wait could return too early
		go func(c []int) {
			defer wg.Done()
			sortFn(c) // chunks do not overlap, so no mutex is needed
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns the numbers from nums in a new sorted slice.
// Link: https://share.gemini.google/l24ZAFOqN62i
func ConcurrentSort(nums []int) []int {
	// The chunks share memory with the slice they come from, so split a copy.
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	chunks := SplitChunks(numsCopy, ChunkCount(len(numsCopy)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line and skips blank lines. The error for
// an invalid line contains its line number.
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	for i, line := range strings.Split(text, "\n") {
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
