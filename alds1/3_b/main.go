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

type Queue[T any] []T

func (q *Queue[T]) Enqueue(v T) {
	*q = append(*q, v)
}

func (q *Queue[T]) Dequeue() T {
	current := *q
	current_cnt := len(current)
	if current_cnt == 0 {
		panic("queue is empty")
	}

	head_value := current[0]
	*q = current[1:]
	return head_value
}

func (q *Queue[T]) IsNotEmpty() bool {
	return len(*q) > 0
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

type Task struct {
	Name string
	Time int
}

func main() {
	n := read[int]()
	quantum := read[int]()
	total_time := 0
	queue := Queue[Task]{}
	for i := 0; i < n; i++ {
		queue = append(queue, Task{
			Name: read[string](),
			Time: read[int](),
		})
	}

	for queue.IsNotEmpty() {
		task := queue.Dequeue()
		actual_time := min(quantum, task.Time)
		total_time += actual_time
		if task.Time-actual_time > 0 {
			task.Time -= actual_time
			queue.Enqueue(task)
		} else {
			fmt.Printf("%s %d\n", task.Name, total_time)
		}
	}
}
