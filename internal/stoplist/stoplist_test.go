package stoplist

import (
	"sort"
	"testing"
)

func TestManager_AddList(t *testing.T) {
	m := New()

	m.Add("spam")
	m.Add("bad")

	list := m.List()
	sort.Strings(list)

	if len(list) != 2 || list[0] != "bad" || list[1] != "spam" {
		t.Errorf("unexpected list: %v", list)
	}
}

func TestManager_Remove(t *testing.T) {
	m := New()

	m.Add("spam")
	m.Remove("spam")

	if len(m.List()) != 0 {
		t.Errorf("expected empty after remove")
	}
}

func TestManager_Snapshot(t *testing.T) {
	m := New()
	m.Add("a")
	m.Add("b")

	s := m.Snapshot()
	if len(s) != 2 {
		t.Errorf("snapshot size: %d", len(s))
	}

	// Снапшот — копия, изменения в менеджере не влияют
	m.Add("c")
	if len(s) != 2 {
		t.Errorf("snapshot should be immutable")
	}
}
