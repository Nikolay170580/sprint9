package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	result := make([]int, size)
	for i := 0; i < size; i++ {
		// Генерируем числа от 1 до 1_000_000 (положительные)
		result[i] = rand.Intn(1_000_000) + 1
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxVal := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > maxVal {
			maxVal = data[i]
		}
	}
	return maxVal
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	// ВЫЧИСЛЯЕМ РАЗМЕР ЧАСТИ С ОКРУГЛЕНИЕМ ВВЕРХ
	chunkSize := (len(data) + CHUNKS - 1) / CHUNKS
	results := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		start := i * chunkSize
		end := start + chunkSize
		if end > len(data) {
			end = len(data) // Корректируем конец для последней части
		}
		if start >= len(data) {
			start = len(data) // Защита от паники
		}
		chunk := data[start:end]

		go func(index int, ch []int) {
			defer wg.Done()
			results[index] = maximum(ch)
		}(i, chunk)
	}

	wg.Wait()
	return maximum(results)

}

func main() {
	// Инициализация генератора случайных чисел для воспроизводимости
	rand.Seed(42)

	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startSingle := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startSingle).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxSingle, elapsedSingle)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startMulti := time.Now()
	maxMulti := maxChunks(data)
	elapsedMulti := time.Since(startMulti).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxMulti, elapsedMulti)
}
