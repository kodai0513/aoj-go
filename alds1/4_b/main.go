package main

import (
	"fmt"
	"io"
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

func read[T any]() T {
	var v T
	fmt.Scan(&v)
	return v
}

func readN[T any](n int) []T {
	res := make([]T, n)
	for i := 0; i < n; i++ {
		res[i] = read[T]()
	}
	return res
}

func readAll[T any]() []T {
	var res []T
	for {
		var v T
		_, err := fmt.Scan(&v)

		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}

		res = append(res, v)
	}
	return res
}

func binarySearch(length int, arr []int, key int) bool {
	if length <= 0 {
		return false
	}

	middle := length / 2
	if key == arr[middle] {
		return true
	} else if key > arr[middle] {
		right_arr := arr[middle+1:]
		return binarySearch(len(right_arr), right_arr, key)
	} else if key < arr[middle] {
		left_arr := arr[:middle]
		return binarySearch(len(left_arr), left_arr, key)
	}

	return false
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

func main() {
	target_length := read[int]()
	targets := readN[int](target_length)
	key_length := read[int]()
	keys := readN[int](key_length)

	ans := 0
	for i := 0; i < key_length; i++ {
		if binarySearch(target_length, targets, keys[i]) {
			ans++
		}
	}

	fmt.Println(ans)
}
