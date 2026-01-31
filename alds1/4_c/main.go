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

func main() {
	n := read[int]()
	strs := map[string]string{}
	for i := 0; i < n; i++ {
		command, str := read[string](), read[string]()
		if command == "find" {
			_, ok := strs[str]
			yes_or_no := "no"
			if ok {
				yes_or_no = "yes"
			}

			fmt.Println(yes_or_no)
		}

		if command == "insert" {
			strs[str] = str
		}
	}
}
