package store

import (
	"assetmgmt/internal/model"
)

func (s *MemoryStore) CreateAllocation(a *model.Allocation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.allocations[a.ID] = a
	return nil
}

func (s *MemoryStore) GetAllocation(id string) (*model.Allocation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.allocations[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) ListAllocations() []*model.Allocation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Allocation, 0, len(s.allocations))
	for _, a := range s.allocations {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) UpdateAllocation(a *model.Allocation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.allocations[a.ID]; !ok {
		return ErrNotFound
	}
	s.allocations[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteAllocation(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.allocations[id]; !ok {
		return ErrNotFound
	}
	delete(s.allocations, id)
	return nil
}
