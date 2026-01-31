package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var sc = bufio.NewScanner(os.Stdin)
var w = bufio.NewWriter(os.Stdout)

func init() {
	sc.Split(bufio.ScanWords)
	// 必要に応じてバッファサイズを拡張（長い文字列が来る場合）
	// const initialBufSize = 4096
	// const maxBufSize = 1000000
	// sc.Buffer(make([]byte, initialBufSize), maxBufSize)
}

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
	sc.Scan()
	text := sc.Text()

	var v any
	var err error

	switch any(*new(T)).(type) {
	case int:
		var i int
		i, err = strconv.Atoi(text)
		if err != nil {
			panic(err)
		}
		v = i
	case string:
		v = text
	default:
		panic("unsupported type")
	}

	return v.(T)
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
	for sc.Scan() {
		text := sc.Text()
		var v any
		switch any(*new(T)).(type) {
		case int:
			i, _ := strconv.Atoi(text)
			v = i
		case string:
			v = text
		}
		res = append(res, v.(T))
	}
	return res
}

func outputSlice[T any](arr []T) {
	for i, v := range arr {
		if i > 0 {
			fmt.Fprint(w, " ")
		}
		fmt.Fprint(w, v)
	}
	fmt.Fprintln(w)
}

func check(max int, k int, n int, arr []int) bool {
	count := 1
	sum := 0

	for i := 0; i < n; i++ {

		if arr[i] > max {
			return false
		}

		if sum+arr[i] > max {
			count++
			sum = arr[i]
		} else {
			sum += arr[i]
		}
	}

	return count <= k
}

func main() {
	defer w.Flush()
	n := read[int]()
	k := read[int]()
	vs := readN[int](n)

	maxW := 0
	sumW := 0
	for i := 0; i < n; i++ {
		maxW = max(maxW, vs[i])
		sumW += vs[i]
	}
	left := 0
	right := sumW

	for right-left > 1 {
		mid := (left + right) / 2
		if check(mid, k, n, vs) {
			right = mid
		} else {
			left = mid
		}
	}

	fmt.Println(right)
}
