package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8

	maxRandomValue = 1_000_000
)

// generateRandomElements returns size random integers in [1, maxRandomValue].
// It returns an empty slice when size is zero or negative.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(maxRandomValue) + 1
	}
	return data
}

// maximum returns the largest value without modifying data, or 0 if it is empty.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}
	return maxValue
}

// maxChunks finds the maximum using CHUNKS goroutines, or returns 0 for empty data.
// It reads data without modifying it; callers must not modify data during the search.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	chunkMaxima := make([]int, CHUNKS)
	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}

		// Empty chunks use an existing value so negative maxima stay negative.
		chunkMaxima[i] = data[0]
		go func(index int, chunk []int) {
			defer wg.Done()
			if len(chunk) > 0 {
				chunkMaxima[index] = maximum(chunk)
			}
		}(i, data[start:end])
	}

	wg.Wait()
	return maximum(chunkMaxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	sequentialMax := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", sequentialMax, elapsed)

	fmt.Printf("Ищем максимальное значение в %d горутинах\n", CHUNKS)
	start = time.Now()
	parallelMax := maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", parallelMax, elapsed)
	if sequentialMax != parallelMax {
		log.Fatalf("Результаты поиска не совпадают: %d и %d", sequentialMax, parallelMax)
	}
	fmt.Println("Результаты совпадают")
}
