package stoplist

import "sync"

type Manager struct {
	words map[string]struct{}
	mu    sync.RWMutex
}

func New() *Manager {
	return &Manager{
		words: make(map[string]struct{}),
	}
}

func (m *Manager) Add(word string) {
	m.mu.Lock()
	m.words[word] = struct{}{}
	m.mu.Unlock()
}

func (m *Manager) Remove(word string) {
	m.mu.Lock()
	delete(m.words, word)
	m.mu.Unlock()
}

func (m *Manager) List() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]string, 0, len(m.words))
	for w := range m.words {
		list = append(list, w)
	}
	return list
}

// Snapshot возвращает копию стоп-листа для передачи в sliding window.
func (m *Manager) Snapshot() map[string]struct{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := make(map[string]struct{}, len(m.words))
	for w := range m.words {
		cp[w] = struct{}{}
	}
	return cp
}
