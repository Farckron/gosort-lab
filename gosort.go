// Serhii Voitov 251ADC006
// Resources used: AI (Claude Code, Opus 5.5, one local session, no public link; I can show the history on request); A Tour of Go; the assignment text (sync.WaitGroup and strconv hints in section 6)

// AI (Claude Code): prompt "Implement the gosort lab in Go from the task
//   description. Keep the code clean, short, simple and easy to understand,
//   and stick to what the Tour of Go and the assignment cover." It also got
//   the starter files and the sample tests. The whole file was written in
//   that session (see the git history).

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Serhii"
	StudentSurname = "Voitov"
	StudentID      = "251ADC006"
)

func ChunkCount(n int) int {
	k := 4
	for k*k < n {
		k++
	}
	return k
}

func SplitChunks(nums []int, k int) [][]int {
	size := len(nums) / k
	extra := len(nums) % k
	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

func MergeTwo(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}

func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i])
			}
		}
		chunks = next
	}
	return MergeTwo(chunks[0], nil)
}

func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)
	chunks := SplitChunks(work, ChunkCount(len(work)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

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
