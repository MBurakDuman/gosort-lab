// Mehmet Burak Duman 241ADB160
// Resources used: A Tour of Go (go.dev/tour), lab assignment text, Go standard library docs (pkg.go.dev: sync, strconv, strings, fmt),AI assistant for help with writing and checking the functions

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "MehmetBurak"
	StudentSurname = "Duman"
	StudentID      = "241ADB160"
)

func ChunkCount(n int) int {
	r := 0
	for r*r < n {
		r++
	}
	if r < 4 {
		return 4
	}
	return r
}

func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		n := size
		if i < extra {
			n++
		}
		chunk := make([]int, n)
		copy(chunk, nums[start:start+n])
		chunks[i] = chunk
		start += n
	}
	return chunks
}

func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, c := range chunks {
		result = MergeTwo(result, c)
	}
	return result
}

func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(c)
	}
	wg.Wait()
}

func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)
	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := []int{}
	for i, line := range lines {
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
