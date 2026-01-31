package main

import (
	"fmt"
	"strconv"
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

func bubbleSort(arr []string) {
	for i := 1; i < len(arr); i++ {
		j := i - 1
		cn, _ := strconv.Atoi(string(arr[j][1]))
		nn, _ := strconv.Atoi(string(arr[j+1][1]))
		for j >= 0 && cn > nn {
			tmp := arr[j]
			arr[j] = arr[j+1]
			arr[j+1] = tmp

			j--

			if j >= 0 {
				cn, _ = strconv.Atoi(string(arr[j][1]))
				nn, _ = strconv.Atoi(string(arr[j+1][1]))
			}
		}
	}
}

func selectionSort(arr []string) {
	for i := 0; i < len(arr); i++ {
		min_index := i

		for j := i + 1; j < len(arr); j++ {
			cn, _ := strconv.Atoi(string(arr[j][1]))
			min_n, _ := strconv.Atoi(string(arr[min_index][1]))
			if cn < min_n {
				min_index = j
			}
		}

		if min_index != i {
			tmp := arr[min_index]
			arr[min_index] = arr[i]
			arr[i] = tmp
		}
	}
}

func isStable(before []string, after []string) bool {
	n := len(before)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			valI, _ := strconv.Atoi(string(before[i][1]))
			valJ, _ := strconv.Atoi(string(before[j][1]))

			if valI == valJ {
				for a := 0; a < n; a++ {
					for b := a + 1; b < n; b++ {
						if after[b] == before[i] && after[a] == before[j] {
							return false
						}
					}
				}
			}
		}
	}
	return true
}

func main() {
	n := next[int]()
	arr := nextSlice[string](n)
	arrs1 := make([]string, len(arr))
	arrs2 := make([]string, len(arr))
	copy(arrs1, arr)
	copy(arrs2, arr)
	bubbleSort(arrs1)
	selectionSort(arrs2)
	outputSlice(arrs1)
	if isStable(arr, arrs1) {
		fmt.Println("Stable")
	} else {
		fmt.Println("Not stable")
	}
	outputSlice(arrs2)
	if isStable(arr, arrs2) {
		fmt.Println("Stable")
	} else {
		fmt.Println("Not stable")
	}
}
