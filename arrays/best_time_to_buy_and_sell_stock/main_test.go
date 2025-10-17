package main

import "testing"

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{
			name:   "Standard case",
			prices: []int{7, 1, 5, 3, 6, 4},
			want:   5,
		},
		{
			name:   "No profit",
			prices: []int{7, 6, 4, 3, 1},
			want:   0,
		},
		{
			name:   "Empty slice",
			prices: []int{},
			want:   0,
		},
		{
			name:   "Single element",
			prices: []int{5},
			want:   0,
		},
		{
			name:   "Profit at the end",
			prices: []int{1, 2, 3, 4, 5},
			want:   4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxProfit(tt.prices); got != tt.want {
				t.Errorf("maxProfit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMaxProfitWithLargeValues(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{
			name:   "Standard case",
			prices: []int{7, 1, 5, 3, 6, 4},
			want:   5,
		},
		{
			name:   "No profit",
			prices: []int{7, 6, 4, 3, 1},
			want:   0,
		},
		{
			name:   "Empty slice",
			prices: []int{},
			want:   0,
		},
		{
			name:   "Single element",
			prices: []int{5},
			want:   0,
		},
		{
			name:   "Profit at the end",
			prices: []int{1, 2, 3, 4, 5},
			want:   4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxProfitWithLargeValues(tt.prices); got != tt.want {
				t.Errorf("maxProfitWithLargeValues() = %v, want %v", got, tt.want)
			}
		})
	}
}
