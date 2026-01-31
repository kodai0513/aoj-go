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

func outputSlice[T any](arr []T) {
	for i, v := range arr {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(v)
	}
	fmt.Println()
}

func linearSearch(length int, search_arr []int, key int) bool {
	search_arr = append(search_arr, key)
	i := 0
	for search_arr[i] != key {
		i++
	}

	return i != length
}

func main() {
	n := read[int]()
	ss := readN[int](n)
	q := read[int]()
	ts := readN[int](q)

	ans := 0
	for i := 0; i < q; i++ {
		if linearSearch(n, ss, ts[i]) {
			ans++
		}
	}

	fmt.Println(ans)
}
