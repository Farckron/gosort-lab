// Serhii Voitov 251ADC006
// Resources used: AI (Claude Code, Opus 5.5, one local session, no public link; I can show the history on request); A Tour of Go; the assignment text (sync.WaitGroup and strconv hints in section 6)

// AI (Claude Code): prompt "Implement the gosort lab in Go from the task
//   description. Keep the code clean, short, simple and easy to understand,
//   and stick to what the Tour of Go and the assignment cover." It also got
//   the starter files and the sample tests. The whole file was written in
//   that session (see the git history).

package main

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
	return nil
}

func MergeAll(chunks [][]int) []int {
	return nil
}

func SortChunks(chunks [][]int, sortFn func([]int)) {
}

func ConcurrentSort(nums []int) []int {
	return nil
}

func ParseNumbers(text string) ([]int, error) {
	return nil, nil
}
