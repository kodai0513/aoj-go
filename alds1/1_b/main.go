package main

import (
	"bufio"
	"fmt"
	"os"
)

var sc = bufio.NewScanner(os.Stdin)

func init() {
	sc.Split(bufio.ScanWords)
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

func gcd(x int, y int) int {
	if y == 0 {
		return x
	}

	return gcd(y, x%y)
}

func main() {
	x := next[int]()
	y := next[int]()

	fmt.Println(gcd(x, y))
}
