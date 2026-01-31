package main

import (
	"fmt"
	"io"
	"strconv"
)

type Stack[T any] []T

func (s *Stack[T]) Push(v T) {
	*s = append(*s, v)
}

func (s *Stack[T]) Pop() T {
	current := *s
	current_cnt := len(current)
	if current_cnt == 0 {
		panic("stack is empty")
	}

	head_value := current[current_cnt-1]
	*s = current[:current_cnt-1]
	return head_value
}

func (s *Stack[T]) Peek() T {
	current := *s
	current_cnt := len(current)
	if current_cnt == 0 {
		panic("stack is empty")
	}

	head_value := current[current_cnt-1]
	return head_value
}

func (s *Stack[T]) Len() int {
	return len(*s)
}

func (s *Stack[T]) IsEmpty() bool {
	return len(*s) == 0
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
	xs := readAll[string]()
	stack := Stack[string]{}
	for _, x := range xs {
		stack.Push(x)
		switch stack.Peek() {
		case "+":
			stack.Pop()
			s2 := stack.Pop()
			s1 := stack.Pop()
			num2, _ := strconv.Atoi(s2)
			num1, _ := strconv.Atoi(s1)
			stack.Push(strconv.Itoa(num1 + num2))
		case "-":
			stack.Pop()
			s2 := stack.Pop()
			s1 := stack.Pop()
			num2, _ := strconv.Atoi(s2)
			num1, _ := strconv.Atoi(s1)
			stack.Push(strconv.Itoa(num1 - num2))
		case "*":
			stack.Pop()
			s2 := stack.Pop()
			s1 := stack.Pop()
			num2, _ := strconv.Atoi(s2)
			num1, _ := strconv.Atoi(s1)
			stack.Push(strconv.Itoa(num1 * num2))
		}
	}

	fmt.Println(stack.Pop())
}
