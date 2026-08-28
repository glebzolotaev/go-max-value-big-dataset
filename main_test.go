package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	zero := generateRandomElements(0)
	if len(zero) != 0 {
		t.Errorf("generateRandomElements(0) should return an empty slice, but got length %d", len(zero))
	}

	size := 1000
	data := generateRandomElements(size)
	if len(data) != size {
		t.Errorf("expected length %d, got %d", size, len(data))
	}

	for _, v := range data {
		if v <= 0 {
			t.Errorf("all elements must be positive, found: %d", v)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{5}, 5},
		{"multiple elements", []int{1, 3, 2, 9, 4}, 9},
		{"all identical", []int{7, 7, 7}, 7},
		{"maximum at the beginning", []int{10, 1, 2}, 10},
		{"maximum at the end", []int{1, 2, 15}, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.expected {
				t.Errorf("maximum(%v) = %d; expected %d", tt.data, got, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"small slice", []int{3, 1, 4, 1, 5, 9}, 9},
		{"all identical", []int{2, 2, 2, 2}, 2},
		{"maximum in the middle", []int{1, 8, 3}, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.expected {
				t.Errorf("maxChunks(%v) = %d; expected %d", tt.data, got, tt.expected)
			}
		})
	}
}
