package main

import (
	"fmt"
	"io"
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

func (s *Stack[T]) IsNotEmpty() bool {
	return len(*s) > 0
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

type Puddle struct {
	Pos  int
	Area int
}

func main() {
	input := read[string]()
	elements := []rune(input)
	element_length := len(elements)
	slash := Stack[int]{}
	puddles := Stack[Puddle]{}
	area_total := 0
	for i := 0; i < element_length; i++ {
		if elements[i] == '\\' {
			slash.Push(i)
		} else if elements[i] == '/' && slash.IsNotEmpty() {
			j := slash.Pop()

			area := i - j
			area_total += area

			for puddles.IsNotEmpty() && puddles.Peek().Pos > j {
				area += puddles.Pop().Area
			}
			puddles.Push(Puddle{
				Pos:  j,
				Area: area,
			})
		}
	}

	results := []int{len(puddles)}
	for i := 0; i < len(puddles); i++ {
		results = append(results, puddles[i].Area)
	}

	fmt.Println(area_total)
	outputSlice(results)
}
