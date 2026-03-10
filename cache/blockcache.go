package cache

import (
	"bigTable/types"
	"sync"
)

type node struct {
	key   string
	cells []*types.Cell
	prev  *node
	next  *node
}

type BlockCache struct {
	mu      sync.Mutex
	data    map[string]*node
	head    *node
	tail    *node
	maxSize int
}

func NewBlockCache(maxSize int) *BlockCache {
	b := &BlockCache{maxSize: maxSize, data: make(map[string]*node), head: &node{}, tail: &node{}}
	b.head.next = b.tail
	b.tail.prev = b.head
	return b
}

func (b *BlockCache) removeNode(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (b *BlockCache) addNode(n *node) {
	n.prev = b.head
	n.next = b.head.next

	b.head.next.prev = n
	b.head.next = n
}

func (b *BlockCache) evict() {
	victim := b.tail.prev
	b.removeNode(victim)
	delete(b.data, victim.key)
}

func (b *BlockCache) moveToFront(n *node) {
	b.removeNode(n)
	b.addNode(n)
}

func (b *BlockCache) Get(key string) ([]*types.Cell, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if n, ok := b.data[key]; ok {
		b.moveToFront(n)
		return n.cells, true
	}
	return nil, false
}

func (b *BlockCache) Put(key string, cells []*types.Cell) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if n, ok := b.data[key]; ok {
		n.cells = cells
		b.moveToFront(n)
		return
	}
	newNode := &node{
		key:   key,
		cells: cells,
	}
	b.data[key] = newNode
	b.addNode(newNode)
	if len(b.data) > b.maxSize {
		b.evict()
	}
}
