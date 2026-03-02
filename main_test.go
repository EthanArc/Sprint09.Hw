package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	// Table of test cases
	tests := []struct {
		name string
		size int
		want int // expected length
	}{
		{"Zero size returns nil", 0, 0},
		{"Single element", 1, 1},
		{"Small batch", 5, 5},
		{"Large batch", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			// 1. Verify correct length
			if len(got) != tt.want {
				t.Errorf("generateRandomElements(%d) length = %d, want %d", tt.size, len(got), tt.want)
			}

			// 2. Handle specific return for size 0
			if tt.size == 0 && got != nil {
				t.Errorf("generateRandomElements(0) expected nil, got %v", got)
			}

			// 3. Optional: Verify randomness (minimal check)
			// Ensure it doesn't just return zeros if size > 0
			if tt.size > 1 {
				allZeros := true
				for _, v := range got {
					if v != 0 {
						allZeros = false
						break
					}
				}
				if allZeros {
					t.Log("Warning: all elements are zero. This is possible but unlikely.")
				}
			}
		})
	}
}
func TestMaximum(t *testing.T) {
	// Define test cases in a slice of structs
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"nil slice", nil, 0},
		{"single element", []int{5}, 5},
		{"positive numbers", []int{1, 3, 2, 8, 4}, 8},
		{"negative numbers", []int{-5, -1, -10, -2}, -1},
		{"mixed numbers", []int{-10, 0, 10}, 10},
		{"all identical", []int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		// Use t.Run to create subtests for each case
		t.Run(tt.name, func(t *testing.T) {
			actual := maximum(tt.input)
			if actual != tt.expected {
				t.Errorf("maximum(%v) = %d; want %d", tt.input, actual, tt.expected)
			}
		})
	}
}
