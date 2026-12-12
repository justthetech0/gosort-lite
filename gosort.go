// Emre Onal 251ADB134
// Resources used: Claude (Anthropic) - https://claude.ai/share/LINK ; Go Tour (go.dev/tour)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
) // Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Emre"
	StudentSurname = "Onal"
	StudentID      = "251ADB134"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Claude): prompt "ChunkCount için ceil(sqrt(n)) nasıl hesaplanır" - integer loop idea.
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
// AI (Claude): prompt "SplitChunks nasıl tasarlanır" - base = n/k, extra = n%k idea.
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

// AI (Claude): prompt "MergeTwo iki indeksle nasıl yazılır" - two-index merge idea.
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

// AI (Claude): prompt "MergeAll nasıl yazılır, büyük girdilerde hızlı olsun" - merge in pairs, round by round.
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

// AI (Claude): prompt "SortChunks için her parçaya bir goroutine açıp nasıl beklerim" - sync.WaitGroup idea.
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

// AI (Claude): prompt "ConcurrentSort'ta nums neden değişir, nasıl önlerim" - copy first idea.
func ConcurrentSort(nums []int) []int {
	data := make([]int, len(nums))
	copy(data, nums) // chunks are sub-slices, so sort a copy and leave nums unchanged
	k := ChunkCount(len(data))
	chunks := SplitChunks(data, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// / AI (Claude): prompt "ParseNumbers satır satır nasıl okunur, hatada satır numarası" - Split/TrimSpace/Atoi idea.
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
