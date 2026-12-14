// Kamer Akcin 241ADB155
// Resources used: RTU Go Graded Lab handout and starter files; OpenAI ChatGPT (conversation link pending).
// ChatGPT prompt: "40dk icinde bir odev yapmamiz lazim", followed by the full "Graded lab: Concurrent Chunk Sorting in Go" task.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Kamer"
	StudentSurname = "Akcin"
	StudentID      = "241ADB155"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// ChatGPT (prompt above) helped round the square root up using integer division.
	if n <= 16 {
		return 4
	}
	root := int(math.Sqrt(float64(n)))
	// This tests root*root < n without overflowing a large int.
	if root <= (n-1)/root {
		root++
	}
	return root
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// ChatGPT (prompt above) helped distribute the remainder to the first chunks.
	chunks := make([][]int, k)
	size, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// ChatGPT (prompt above) helped implement the handout's two-index merge.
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
	merged = append(merged, a[i:]...)
	return append(merged, b[j:]...)
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// ChatGPT (prompt above) helped merge the halves in a balanced order.
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return append([]int{}, chunks[0]...)
	}
	middle := len(chunks) / 2
	left := MergeAll(chunks[:middle])
	right := MergeAll(chunks[middle:])
	return MergeTwo(left, right)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// ChatGPT (prompt above) helped adapt the WaitGroup example from handout section 6.
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(part []int) {
			defer wg.Done()
			sortFn(part)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// ChatGPT (prompt above) helped apply the handout's advice to copy the input.
	work := make([]int, len(nums))
	copy(work, nums)
	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// ChatGPT (prompt above) helped use section 6's parsing steps and report the original line number.
	var numbers []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, n)
	}
	return numbers, nil
}
