package main

import (
	"fmt"
	"testing"
)

// Тест генерации: проверяет пустой слайс при некорректном размере и корректный диапазон значений
func TestGenerateRandomElements(t *testing.T) {
	// size <= 0 → пустой слайс
	if len(generateRandomElements(0)) != 0 {
		t.Error("size 0 must return empty slice")
	}
	if len(generateRandomElements(-5)) != 0 {
		t.Error("negative size must return empty slice")
	}

	// Корректный размер и диапазон [1, 1_000_000]
	size := 100
	result := generateRandomElements(size)
	if len(result) != size {
		t.Errorf("expected length %d, got %d", size, len(result))
	}
	for i, v := range result {
		if v <= 0 || v > 1_000_000 {
			t.Errorf("index %d: value %d out of range [1, 1_000_000]", i, v)
		}
	}
}

// Тест поиска максимума: проверяет все сценарии (пустой слайс, отрицательные, смешанные значения)
func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", []int{}, 0},
		{"single", []int{42}, 42},
		{"positive", []int{1, 5, 3, 9, 2}, 9},
		{"negative", []int{-5, -2, -10, -1}, -1},
		{"mixed", []int{-10, 0, 5, -3, 100}, 100},
		{"same", []int{7, 7, 7}, 7},
		{"two", []int{10, 5}, 10},
		{"large", []int{999999, 1, 500000}, 999999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// Тест параллельного поиска: сверяет результат с однопоточной версией для разных размеров данных
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", []int{}, 0},
		{"single", []int{99}, 99},
		{"less than chunks", []int{5, 2, 8}, 8},
		{"exact chunks", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"non-divisible", []int{10, 20, 5, 15, 25, 30, 1, 100, 50}, 100},
		{"tail check", []int{3, 7, 2, 9, 1, 8, 4, 6, 5, 10}, 10},
		{"same values", []int{42, 42, 42, 42}, 42},
		{"larger", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			single := maximum(tt.data)
			multi := maxChunks(tt.data)
			if single != tt.want || multi != tt.want {
				t.Errorf("single=%v multi=%v, want %v", single, multi, tt.want)
			}
			if single != multi {
				t.Errorf("results mismatch: %v vs %v", single, multi)
			}
		})
	}
}

// Тест крайних случаев: проверяет обработку "хвоста" и размеров близких к CHUNKS
func TestMaxChunksEdgeCases(t *testing.T) {
	cases := []struct {
		size int
	}{
		{7},  // CHUNKS-1
		{8},  // CHUNKS
		{9},  // CHUNKS+1
		{15}, // 2*CHUNKS-1
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("size_%d", c.size), func(t *testing.T) {
			data := make([]int, c.size)
			for i := range data {
				data[i] = i + 1
			}
			if c.size > 0 {
				data[c.size-1] = 999999
			}
			if got := maxChunks(data); got != 999999 {
				t.Errorf("got %d, want 999999", got)
			}
		})
	}
}

// Тест консистентности: результат не зависит от количества запусков 
func TestMaxChunksConsistency(t *testing.T) {
	data := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	for i := 0; i < 10; i++ {
		if got := maxChunks(data); got != 100 {
			t.Errorf("run %d: got %d, want 100", i, got)
		}
	}
}