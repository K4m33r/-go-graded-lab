// Kamer Akcin 241ADB155
// Resources used: RTU Go Graded Lab handout and starter files, OpenAI ChatGPT https://chatgpt.com/share/6b1fc002-7670-83eb-8596-be8e8955d6d1
// ChatGPT was used for implementation and testing. The prompt was "40dk icinde bir odev yapmamiz lazim"
// followed by the full "Graded lab: Concurrent Chunk Sorting in Go" assignment.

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
// ceil(sqrt(n)), but never fewer than 4. (grade 4, ChatGPT)
func ChunkCount(n int) int {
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
// Chunk sizes differ by at most 1, and the larger chunks come first. (grade 5, ChatGPT)
func SplitChunks(nums []int, k int) [][]int {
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

// MergeTwo merges two sorted slices using two indexes. (grade 6, ChatGPT)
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
	merged = append(merged, a[i:]...)
	return append(merged, b[j:]...)
}

// MergeAll recursively merges two halves of the sorted chunks. (grade 7, ChatGPT)
func MergeAll(chunks [][]int) []int {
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
// and waits for them with a WaitGroup. (grade 8, ChatGPT)
func SortChunks(chunks [][]int, sortFn func([]int)) {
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
// nums itself must not change. (grade 9, ChatGPT)
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)
	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10, ChatGPT)
func ParseNumbers(text string) ([]int, error) {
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
