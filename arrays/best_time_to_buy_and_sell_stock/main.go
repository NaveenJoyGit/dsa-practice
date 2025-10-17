package main

import (
	"fmt"
	"math"
)

// This program solves the "Best Time to Buy and Sell Stock" problem.
// The problem is to find the maximum profit that can be achieved by buying a stock on one day
// and selling it on a future day.
// You are given an array `prices` where `prices[i]` is the price of a given stock on the `i`th day.

func maxProfit(prices []int) int {
	// If there are fewer than two prices, we cannot make a profit.
	if len(prices) < 2 {
		return 0
	}

	// Initialize minPrice to the first day's price and maxProfit to 0.
	minPrice := prices[0]
	maxProfit := 0

	// Iterate through the prices starting from the second day.
	for i := 1; i < len(prices); i++ {
		// Calculate the potential profit if we sell on the current day.
		potentialProfit := prices[i] - minPrice

		// If the potential profit is greater than the max profit seen so far, update maxProfit.
		if potentialProfit > maxProfit {
			maxProfit = potentialProfit
		}

		// If the current price is lower than the minimum price seen so far, update minPrice.
		if prices[i] < minPrice {
			minPrice = prices[i]
		}
	}

	return maxProfit
}

func maxProfitWithLargeValues(prices []int) int {
	// Initialize minPrice to a very large number to ensure the first price is always smaller.
	minPrice := math.MaxInt64
	// Initialize maxProfit to 0.
	maxProfit := 0

	// Iterate through each price in the array.
	for _, price := range prices {
		// If the current price is less than the minimum price found so far, update minPrice.
		if price < minPrice {
			minPrice = price
		// Otherwise, if the profit from selling at the current price is greater than maxProfit, update maxProfit.
		} else if price-minPrice > maxProfit {
			maxProfit = price - minPrice
		}
	}

	return maxProfit
}

func main() {
	prices := []int{7, 1, 5, 3, 6, 4}
	fmt.Println("Max profit is:", maxProfit(prices))
	fmt.Println("Max profit with large values is:", maxProfitWithLargeValues(prices))
}
