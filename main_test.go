package main

// Пишите тесты в этом файле

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-1, 0, 1, 7, 8, 9, 1_000} {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			data := generateRandomElements(size)
			wantLength := max(size, 0)
			if len(data) != wantLength {
				t.Fatalf("len = %d, want %d", len(data), wantLength)
			}
			for i, value := range data {
				if value < 1 || value > maxRandomValue {
					t.Errorf("data[%d] = %d, want [1, %d]", i, value, maxRandomValue)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil", want: 0},
		{name: "empty", data: []int{}, want: 0},
		{name: "single", data: []int{5}, want: 5},
		{name: "single_negative", data: []int{-5}, want: -5},
		{name: "zeros", data: []int{0, 0}, want: 0},
		{name: "negative", data: []int{-9, -1, -4}, want: -1},
		{name: "mixed", data: []int{-9, 0, 6, -4}, want: 6},
		{name: "first", data: []int{9, 4, 1}, want: 9},
		{name: "last", data: []int{1, 4, 9}, want: 9},
		{name: "middle", data: []int{1, 9, 4}, want: 9},
		{name: "repeated", data: []int{9, 9, 9}, want: 9},
		{name: "int_bounds", data: []int{math.MinInt, math.MaxInt}, want: math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.data)
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
			if !slices.Equal(tt.data, before) {
				t.Error("maximum modified its input")
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	if got := maxChunks(nil); got != 0 {
		t.Errorf("maxChunks(nil) = %d, want 0", got)
	}
	if got := maxChunks([]int{}); got != 0 {
		t.Errorf("maxChunks(empty) = %d, want 0", got)
	}

	// Move the maximum through every index, including boundaries and remainders.
	for _, size := range []int{1, 2, 7, 8, 9, 15, 16, 17, 63, 64, 65} {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			for _, want := range []int{-1, 0, 10} {
				for position := 0; position < size; position++ {
					data := make([]int, size)
					for i := range data {
						data[i] = -5
					}
					data[position] = want
					before := slices.Clone(data)
					if got := maxChunks(data); got != want {
						t.Errorf("position %d: maxChunks = %d, want %d", position, got, want)
					}
					if !slices.Equal(data, before) {
						t.Fatal("maxChunks modified its input")
					}
				}
			}
		})
	}
}

func TestSearchesAgree(t *testing.T) {
	data := generateRandomElements(100_003)
	want := slices.Max(data)
	if got := maximum(data); got != want {
		t.Errorf("maximum = %d, want %d", got, want)
	}
	if got := maxChunks(data); got != want {
		t.Errorf("maxChunks = %d, want %d", got, want)
	}
}
