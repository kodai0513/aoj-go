package main

import (
	"fmt"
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

func bubbleSort(arr []int) int {
	sort_cnt := 0
	for i := 1; i < len(arr); i++ {
		j := i - 1
		for j >= 0 && arr[j] > arr[j+1] {
			tmp := arr[j]
			arr[j] = arr[j+1]
			arr[j+1] = tmp
			j--
			sort_cnt++
		}
	}

	return sort_cnt
}

func main() {
	n := next[int]()
	arr := nextSlice[int](n)
	sort_cnt := bubbleSort(arr)
	outputSlice(arr)
	fmt.Println(sort_cnt)
}
