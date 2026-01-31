package main

import (
	"fmt"
	"math"
)

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func next[T any]() T {
	var v T
	fmt.Scan(&v)
	return v
}

func nextSlice[T any](n int) []T {
	res := make([]T, n)
	for i := 0; i < n; i++ {
		res[i] = next[T]()
	}
	return res
}

func outputSlice[T any](arr []T) {
	for i, v := range arr {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(v)
	}
	fmt.Println()
}

func maximumBenefit(arr []int) int {
	min_value := arr[0]
	max_benefit := math.MinInt

	for i := 1; i < len(arr); i++ {
		max_benefit = max(max_benefit, arr[i]-min_value)
		min_value = min(min_value, arr[i])
	}

	return max_benefit
}

func main() {
	n := next[int]()

	fmt.Println(maximumBenefit(nextSlice[int](n)))
}
