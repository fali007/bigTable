package chubby

import (
	"bigTable/types"
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type ChubbySession struct {
	id       string
	leaseExp time.Time
	mu       sync.RWMutex
}

func (s *ChubbySession) isValid() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Now().Before(s.leaseExp)
}

type ChubbyNode struct {
	Path     string
	Content  []byte
	Lock     string
	Watchers map[string]chan struct{}
	mu       sync.RWMutex
}

type Chubby struct {
	mu       sync.RWMutex
	nodes    map[string]*ChubbyNode
	sessions map[string]*ChubbySession
	nextID   int64
}

func (c *Chubby) mustCreate(path string) {
	c.nodes[path] = &ChubbyNode{Path: path, Watchers: make(map[string]chan struct{})}
}

func NewChubby() *Chubby {
	c := &Chubby{
		nodes:    make(map[string]*ChubbyNode),
		sessions: make(map[string]*ChubbySession),
	}
	c.mustCreate("/bigtable/master-lock")
	c.mustCreate("/bigtable/root-tablet-location")
	c.mustCreate("/bigtable/servers")
	c.mustCreate("/bigtable/acls")
	return c
}

func (c *Chubby) OpenSession() *ChubbySession {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := fmt.Sprintf("session-%d", atomic.AddInt64(&c.nextID, 1))
	s := &ChubbySession{id: id, leaseExp: time.Now().Add(types.ChubbyLeaseDuration)}
	c.sessions[id] = s
	return s
}

func (c *Chubby) RenewLease(s *ChubbySession) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s.leaseExp = time.Now().Add(types.ChubbyLeaseDuration)
}

func (c *Chubby) CreateNode(path string, content []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.nodes[path]; ok {
		return fmt.Errorf("chubby: node %q already exists", path)
	}
	c.nodes[path] = &ChubbyNode{Path: path, Content: content, Watchers: make(map[string]chan struct{})}
	return nil
}

func (c *Chubby) SetContent(path string, content []byte, s *ChubbySession) error {
	if !s.isValid() {
		return fmt.Errorf("chubby: session expired")
	}
	c.mu.Lock()
	node, ok := c.nodes[path]
	c.mu.Unlock()

	if !ok {
		return fmt.Errorf("chubby: node %q not found", path)
	}
	node.mu.Lock()
	node.Content = append([]byte(nil), content...)
	for _, ch := range node.Watchers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	node.mu.Unlock()
	return nil
}

func (c *Chubby) GetContent(path string) ([]byte, error) {
	c.mu.Lock()
	node, ok := c.nodes[path]
	c.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("chubby: node %q not found", path)
	}
	node.mu.Lock()
	defer node.mu.Unlock()
	return append([]byte(nil), node.Content...), nil
}

func (c *Chubby) TryLock(path string, s *ChubbySession) bool {
	if !s.isValid() {
		return false
	}
	c.mu.RLock()
	node, ok := c.nodes[path]
	c.mu.RUnlock()
	if !ok {
		return false
	}
	node.mu.Lock()
	defer node.mu.Unlock()
	if node.Lock == "" {
		node.Lock = s.id
		return true
	}
	return node.Lock == s.id
}

func (c *Chubby) Unlock(path string, s *ChubbySession) {
	c.mu.RLock()
	node, ok := c.nodes[path]
	c.mu.RUnlock()

	if !ok {
		return
	}
	node.mu.Lock()
	defer node.mu.Unlock()
	if node.Lock == s.id {
		node.Lock = ""
		for _, ch := range node.Watchers {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
}

func (c *Chubby) Watch(path string, s *ChubbySession) (<-chan struct{}, error) {
	c.mu.RLock()
	node, ok := c.nodes[path]
	c.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("chubby: node %q not found", path)
	}
	ch := make(chan struct{}, 1)

	node.mu.Lock()
	node.Watchers[s.id] = ch
	node.mu.Unlock()
	return ch, nil
}

func (c *Chubby) ListChildren(prefix string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var children []string
	for path := range c.nodes {
		if strings.HasPrefix(path, prefix+"/") {
			relativePath := strings.TrimPrefix(path, prefix+"/")
			if !strings.Contains(relativePath, "/") {
				children = append(children, path)
			}
		}
	}
	sort.Strings(children)
	return children
}

func (c *Chubby) IsLockHeld(path string) bool {
	c.mu.RLock()
	node, ok := c.nodes[path]
	c.mu.RUnlock()

	if !ok {
		return false
	}
	node.mu.RLock()
	defer node.mu.RUnlock()
	return node.Lock != ""
}

func (c *Chubby) DeleteNode(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if node, ok := c.nodes[path]; ok {
		node.mu.Lock()
		for _, ch := range node.Watchers {
			close(ch)
		}
		node.mu.Unlock()
		delete(c.nodes, path)
	}
}
