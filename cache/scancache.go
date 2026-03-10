package cache

import (
	"bigTable/types"
	"sync"
)

type ScanCache struct {
	mu      sync.Mutex
	data    map[string]*node
	head    *node
	tail    *node
	maxSize int
}

func NewScanCache(maxSize int) *ScanCache {
	return &ScanCache{data: make(map[string]*node), maxSize: maxSize}
}

func (s *ScanCache) removeNode(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (s *ScanCache) addNode(n *node) {
	n.prev = s.head
	n.next = s.head.next

	s.head.next.prev = n
	s.head.next = n
}

func (s *ScanCache) moveToFront(n *node) {
	s.removeNode(n)
	s.addNode(n)
}

func (s *ScanCache) evict() {
	victim := s.tail.prev
	s.removeNode(victim)
	delete(s.data, victim.key)
}

func (s *ScanCache) Get(key string) ([]*types.Cell, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if n, ok := s.data[key]; ok {
		s.moveToFront(n)
		return n.cells, true
	}
	return nil, false
}

func (s *ScanCache) Put(key string, cells []*types.Cell) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if n, ok := s.data[key]; ok {
		s.moveToFront(n)
	}
	newNode := &node{cells: cells, key: key}
	s.data[key] = newNode
	s.addNode(newNode)
	if len(s.data) > s.maxSize {
		s.evict()
	}
}

func (s *ScanCache) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = make(map[string]*node)
	s.head = &node{}
	s.tail = &node{}
}
