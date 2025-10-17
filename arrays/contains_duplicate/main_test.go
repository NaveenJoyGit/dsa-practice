package main

import "testing"

func TestContainsDuplicateWithMap(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want bool
	}{
		{
			name: "Duplicates exist",
			nums: []int{1, 2, 3, 1},
			want: true,
		},
		{
			name: "No duplicates",
			nums: []int{1, 2, 3, 4},
			want: false,
		},
		{
			name: "Empty array",
			nums: []int{},
			want: false,
		},
		{
			name: "Single element",
			nums: []int{1},
			want: false,
		},
		{
			name: "Duplicates at the end",
			nums: []int{1, 2, 3, 3},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsDuplicateWithMap(tt.nums); got != tt.want {
				t.Errorf("containsDuplicateWithMap() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContainsDuplicateWithSort(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want bool
	}{
		{
			name: "Duplicates exist",
			nums: []int{1, 2, 3, 1},
			want: true,
		},
		{
			name: "No duplicates",
			nums: []int{1, 2, 3, 4},
			want: false,
		},
		{
			name: "Empty array",
			nums: []int{},
			want: false,
		},
		{
			name: "Single element",
			nums: []int{1},
			want: false,
		},
		{
			name: "Duplicates at the end",
			nums: []int{1, 2, 3, 3},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a copy to avoid modifying the original slice
			numsCopy := make([]int, len(tt.nums))
			copy(numsCopy, tt.nums)
			if got := containsDuplicateWithSort(numsCopy); got != tt.want {
				t.Errorf("containsDuplicateWithSort() = %v, want %v", got, tt.want)
			}
		})
	}
}
