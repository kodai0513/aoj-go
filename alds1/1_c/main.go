package main

import (
	"fmt"
	"math"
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

func isPrime(n int) bool {
	if n == 1 {
		return false
	}

	if n == 2 {
		return true
	}

	if n%2 == 0 {
		return false
	}

	for i := 3; i <= int(math.Sqrt(float64(n))); i += 2 {
		if n%i == 0 {
			return false
		}
	}

	return true
}

func main() {
	cnt := 0
	n := next[int]()
	for i := 0; i < n; i++ {
		x := next[int]()
		if isPrime(x) {
			cnt++
		}
	}

	fmt.Println(cnt)
}
