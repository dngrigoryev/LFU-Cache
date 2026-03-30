package lfucache

import (
	"errors"
	"iter"

	"github.com/dngrigoryev/lfu-cache/internal/linkedlist"
)

var ErrKeyNotFound = errors.New("key not found")

const DefaultCapacity = 5

type Cache[K comparable, V any] interface {
	Get(key K) (V, error)
	Put(key K, value V)
	All() iter.Seq2[K, V]
	Size() int
	Capacity() int
	GetKeyFrequency(key K) (int, error)
}

type cacheElement[K, V any] struct {
	key   K
	value V
	freq  int
}

type cacheImpl[K comparable, V any] struct {
	cache          linkedlist.List[cacheElement[K, V]]
	values         map[K]*linkedlist.Node[cacheElement[K, V]]
	freqBlockHeads map[int]*linkedlist.Node[cacheElement[K, V]]
	capacity       int
}

func New[K comparable, V any](capacity ...int) *cacheImpl[K, V] {
	initCapacity := DefaultCapacity
	if len(capacity) > 0 {
		initCapacity = capacity[0]
	}
	if initCapacity < 0 {
		panic("attempt to set negative capacity")
	}
	return &cacheImpl[K, V]{
		cache:          linkedlist.NewList[cacheElement[K, V]](),
		values:         make(map[K]*linkedlist.Node[cacheElement[K, V]]),
		freqBlockHeads: make(map[int]*linkedlist.Node[cacheElement[K, V]]),
		capacity:       initCapacity,
	}
}

func (l *cacheImpl[K, V]) shiftHeadIfNeeded(node *linkedlist.Node[cacheElement[K, V]]) {
	if l.freqBlockHeads[node.Value.freq] == node {
		if node.Next() != nil && node.Next().Value.freq == node.Value.freq {
			l.freqBlockHeads[node.Value.freq] = node.Next()
		} else {
			delete(l.freqBlockHeads, node.Value.freq)
		}
	}
}

func (l *cacheImpl[K, V]) increaseElementFrequency(node *linkedlist.Node[cacheElement[K, V]]) {
	l.shiftHeadIfNeeded(node)
	if head, ok := l.freqBlockHeads[node.Value.freq+1]; ok {
		l.cache.Cut(node)
		l.cache.InsertBefore(head, node)
	} else if head, ok := l.freqBlockHeads[node.Value.freq]; ok && head != node {
		l.cache.Cut(node)
		l.cache.InsertBefore(head, node)
	}
	l.freqBlockHeads[node.Value.freq+1] = node
	node.Value.freq++
}

func (l *cacheImpl[K, V]) Get(key K) (V, error) {
	if node, ok := l.values[key]; ok {
		l.increaseElementFrequency(node)
		return node.Value.value, nil
	}
	return *new(V), ErrKeyNotFound
}

func (l *cacheImpl[K, V]) Put(key K, value V) {
	if node, ok := l.values[key]; ok {
		l.increaseElementFrequency(node)
		node.Value.value = value
	} else {
		var tail *linkedlist.Node[cacheElement[K, V]]
		if l.Size() == l.Capacity() {
			tail = l.cache.Back()
			delete(l.values, tail.Value.key)
			l.shiftHeadIfNeeded(tail)
			tail.Value = cacheElement[K, V]{
				key:   key,
				value: value,
				freq:  1,
			}
		} else {
			tail = linkedlist.NewNode(cacheElement[K, V]{
				key:   key,
				value: value,
				freq:  1,
			})
			l.cache.PushBack(tail)
		}
		if head, ok := l.freqBlockHeads[tail.Value.freq]; ok && head != tail {
			l.cache.Cut(tail)
			l.cache.InsertBefore(head, tail)
		}
		l.freqBlockHeads[tail.Value.freq] = tail
		l.values[key] = tail
	}
}

func (l *cacheImpl[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		l.cache.All()(func(e cacheElement[K, V]) bool {
			return yield(e.key, e.value)
		})
	}
}

func (l *cacheImpl[K, V]) Size() int {
	return l.cache.Size()
}

func (l *cacheImpl[K, V]) Capacity() int {
	return l.capacity
}

func (l *cacheImpl[K, V]) GetKeyFrequency(key K) (int, error) {
	if v, ok := l.values[key]; ok {
		return v.Value.freq, nil
	}
	return 0, ErrKeyNotFound
}
