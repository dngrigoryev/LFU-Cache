package linkedlist

import "iter"

type Node[T any] struct {
	prev  *Node[T]
	next  *Node[T]
	list  List[T]
	Value T
}

func NewNode[T any](value T) *Node[T] {
	return &Node[T]{
		prev:  nil,
		next:  nil,
		list:  nil,
		Value: value,
	}
}

func (n *Node[T]) Prev() *Node[T] {
	return n.prev
}

func (n *Node[T]) Next() *Node[T] {
	return n.next
}

type List[T any] interface {
	Cut(*Node[T])
	PushBack(*Node[T])
	InsertBefore(*Node[T], *Node[T])
	Back() *Node[T]
	Size() int
	All() iter.Seq[T]
}

type linkedListImpl[T any] struct {
	head *Node[T]
	tail *Node[T]
	size int
}

func NewList[T any]() *linkedListImpl[T] {
	return &linkedListImpl[T]{
		head: nil,
		tail: nil,
		size: 0,
	}
}

func (l *linkedListImpl[T]) Cut(v *Node[T]) {
	if v.list != l {
		panic("attempt to cut a Node that doesn't belong to the list")
	}
	if l.head == v {
		l.head = v.next
	}
	if l.tail == v {
		l.tail = v.prev
	}
	if v.prev != nil {
		v.prev.next = v.next
	}
	if v.next != nil {
		v.next.prev = v.prev
	}
	v.list = nil
	v.prev = nil
	v.next = nil
	l.size--
}

func (l *linkedListImpl[T]) PushBack(v *Node[T]) {
	v.list = l
	if l.Size() == 0 {
		l.head = v
		l.tail = v
	} else {
		l.tail.next = v
		v.prev = l.tail
		l.tail = v
	}
	l.size++
}

func (l *linkedListImpl[T]) InsertBefore(where *Node[T], v *Node[T]) {
	if where.list != l {
		panic("attempt to insert before the Node that doesn't belong to the list")
	}
	v.list = l
	v.prev = where.prev
	v.next = where
	if where.prev != nil {
		where.prev.next = v
	}
	where.prev = v
	if where == l.head {
		l.head = v
	}
	l.size++
}

func (l *linkedListImpl[T]) Back() *Node[T] { return l.tail }

func (l *linkedListImpl[T]) Size() int {
	return l.size
}

func (l *linkedListImpl[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for cur := l.head; cur != nil; cur = cur.next {
			if !yield(cur.Value) {
				return
			}
		}
	}
}
