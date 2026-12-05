package utils

import (
	"bufio"
	"cmp"
	"os"
	"slices"
	// "runtime"
	// "path/filepath"
)

// func GetInputFilepath() string {
// 	_, currentFile, _, ok := runtime.Caller(0)
// 	if !ok {
// 		panic("failed to get current file path")
// 	}

// 	targetPath := filepath.Join(filepath.Dir(currentFile), "input.txt")
// 	return targetPath
// }

func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

type ItemCount[T comparable] struct {
	Item  T
	Count int
}

func CountOccurrences[T comparable](items []T) map[T]int {
	// Count occurrences using a map
	counts := make(map[T]int)
	for _, item := range items {
		counts[item]++
	}
	return counts
}

func MostCommon[T comparable](items []T) []ItemCount[T] {
	counts := CountOccurrences(items)

	// Convert map to a slice of structs
	freqList := make([]ItemCount[T], 0, len(counts))
	for item, count := range counts {
		freqList = append(freqList, ItemCount[T]{Item: item, Count: count})
	}

	// Sort descending by count
	slices.SortFunc(freqList, func(a, b ItemCount[T]) int {
		return cmp.Compare(b.Count, a.Count)
	})

	return freqList
}

type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	item := q.items[0]
	q.items[0] = zero // Avoid memory leak for pointers
	q.items = q.items[1:]
	return item, true
}