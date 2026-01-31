package main

import (
	"fmt"
)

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

func insertionSort(arr []int) {
	for i := 1; i <= len(arr)-1; i++ {
		v := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > v {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = v

		outputSlice(arr)
	}
}

func main() {

	n := next[int]()
	arr := nextSlice[int](n)
	outputSlice(arr)
	insertionSort(arr)
}
