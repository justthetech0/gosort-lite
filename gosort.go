// Emre Onal 251ADB134
// Resources used: Claude (Anthropic), step-by-step chat: https://claude.ai/share/58cd1205-e100-4a08-8410-cfa3e13a4bfe ; Go Tour (go.dev/tour); assignment text section 6

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Emre"
	StudentSurname = "Onal"
	StudentID      = "251ADB134"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Claude): code from the step-by-step Claude chat (link on line 2), my prompt: "A yolu yapalım".
// I chose the integer loop (option A) instead of math.Sqrt.
func ChunkCount(n int) int {
	k := 1
	for k*k < n { // grow k until k*k >= n, which is ceil(sqrt(n))
		k++
	}
	if k < 4 { // never fewer than 4 chunks
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (Claude): code from the Claude chat (link on line 2), my prompt: "hangisi normal de benim de yazabiliceğim şekilde".
// I chose sub-slices (base = n/k, extra = n%k); ConcurrentSort copies nums first.
func SplitChunks(nums []int, k int) [][]int {
	n := len(nums)
	base := n / k  // every chunk gets at least this many numbers
	extra := n % k // the first `extra` chunks get one more
	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end] // sub-slice: shares memory with nums
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// AI (Claude): code from the Claude chat (link on line 2), step 3 (MergeTwo): two-index merge.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b)) // new slice, a and b are not changed
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] { // take the smaller front element
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...) // whatever is left in a
	result = append(result, b[j:]...) // whatever is left in b
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (Claude): code from the Claude chat (link on line 2), step 4 (MergeAll): merge in pairs,
// round by round, because merging one by one was too slow for large inputs.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		var next [][]int // results of this round
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1])) // merge a pair
			} else {
				next = append(next, chunks[i]) // odd one out goes to the next round
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (Claude): code from the Claude chat (link on line 2), step 5 (SortChunks): sync.WaitGroup,
// one goroutine per chunk (same idea as section 6 of the assignment).
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // one more goroutine to wait for (before starting it)
		go func(c []int) {
			defer wg.Done() // this goroutine is finished
			sortFn(c)       // each goroutine sorts only its own chunk
		}(chunk)
	}
	wg.Wait() // block until every goroutine has called Done
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// AI (Claude): code from the Claude chat (link on line 2), step 6 (ConcurrentSort): copy nums first.
func ConcurrentSort(nums []int) []int {
	data := make([]int, len(nums))
	copy(data, nums) // chunks are sub-slices, so sort a copy and leave nums unchanged
	k := ChunkCount(len(data))
	chunks := SplitChunks(data, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (Claude): code from the Claude chat (link on line 2), step 7 (ParseNumbers): Split, TrimSpace,
// Atoi and fmt.Errorf, as suggested in section 6 of the assignment.
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) // removes spaces, tabs and \r
		if line == "" {
			continue // skip blank lines (they still count for line numbers)
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line) // lines start at 1
		}
		nums = append(nums, n)
	}
	return nums, nil
}
