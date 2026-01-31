package main

import (
	"fmt"
)

var cnt int64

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

func insertionSort(A []int, n int, g int) {
	for i := g; i < n; i++ {
		v := A[i]
		j := i - g
		for j >= 0 && A[j] > v {
			A[j+g] = A[j]
			j = j - g
			cnt++
		}
		A[j+g] = v
	}
}

func main() {
	n := next[int]()
	A := nextSlice[int](n)

	var G []int
	h := 1
	for h <= n {
		G = append(G, h)
		h = 3*h + 1
	}

	m := len(G)
	for i := 0; i < m/2; i++ {
		G[i], G[m-1-i] = G[m-1-i], G[i]
	}

	for i := 0; i < m; i++ {
		insertionSort(A, n, G[i])
	}
	fmt.Println(m)
	outputSlice(G)
	fmt.Println(cnt)
	for _, v := range A {
		fmt.Println(v)
	}
}
