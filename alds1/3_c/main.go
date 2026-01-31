package main

import (
	"fmt"
	"io"
)

type Node struct {
	value int
	prev  *Node
	next  *Node
}

type DoubleLinkedList struct {
	sentinel *Node
}

func NewDoubleLinkedList() *DoubleLinkedList {
	list := &DoubleLinkedList{}
	list.sentinel = &Node{}
	list.sentinel.next = list.sentinel
	list.sentinel.prev = list.sentinel

	return list
}

func (d *DoubleLinkedList) Insert(value int) {
	node := &Node{
		value: value,
	}
	node.next = d.sentinel.next
	d.sentinel.next.prev = node
	d.sentinel.next = node
	node.prev = d.sentinel
}

func (d *DoubleLinkedList) Delete(value int) {
	d.deleteNode(d.listSearch(value))
}

func (d *DoubleLinkedList) DeleteFirst() {
	d.deleteNode(d.sentinel.next)
}

func (d *DoubleLinkedList) DeleteLast() {
	d.deleteNode(d.sentinel.prev)
}

func (d *DoubleLinkedList) Print() {
	cur := d.sentinel.next

	first := true
	for cur != d.sentinel {
		if !first {
			fmt.Print(" ")
		}
		fmt.Print(cur.value)

		first = false
		cur = cur.next
	}
	fmt.Println()
}

func (d *DoubleLinkedList) listSearch(value int) *Node {
	cur := d.sentinel.next
	for cur != d.sentinel && cur.value != value {
		cur = cur.next
	}
	return cur
}

func (d *DoubleLinkedList) deleteNode(node *Node) {
	if node == d.sentinel {
		return
	}

	node.next.prev = node.prev
	node.prev.next = node.next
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
	n := read[int]()
	linked_list := NewDoubleLinkedList()
	for i := 0; i < n; i++ {
		command := read[string]()
		switch command {
		case "insert":
			value := read[int]()
			linked_list.Insert(value)
		case "delete":
			value := read[int]()
			linked_list.Delete(value)
		case "deleteFirst":
			linked_list.DeleteFirst()
		case "deleteLast":
			linked_list.DeleteLast()
		}
	}

	linked_list.Print()
}
