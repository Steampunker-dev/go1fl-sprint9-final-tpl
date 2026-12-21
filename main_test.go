package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-1, 0, 1, 1000} {
		data := generateRandomElements(size)
		if len(data) != max(size, 0) {
			t.Errorf("generateRandomElements(%d): получено %d элементов", size, len(data))
		}
		for i, value := range data {
			if value <= 0 {
				t.Errorf("data[%d] = %d, ожидалось положительное число", i, value)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{5}, 5},
		{[]int{9, 3, 1}, 9},
		{[]int{2, 7, 7, 4}, 7},
		{[]int{1, 3, 8}, 8},
		{[]int{-5, -2, -8}, -2},
	}
	for _, tt := range tests {
		if got := maximum(tt.data); got != tt.want {
			t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, got, tt.want)
		}
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{nil, 0},
		{[]int{-3}, -3},
		{[]int{4, 8, 2}, 8},
		{[]int{-8, -3, -1, -5, -6, -2, -7, -4}, -1},
		{[]int{3, 1, 2, 5, 6, 8, 7, 4, 9}, 9},
		{[]int{1, 4, 2, 8, 3, 5, 7, 6, 9, 12, 10, 11, 3, 8, 5, 4}, 12},
	}
	for _, tt := range tests {
		if got := maxChunks(tt.data); got != tt.want {
			t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.data, got, tt.want)
		}
	}
}
