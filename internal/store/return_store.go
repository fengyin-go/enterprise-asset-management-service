package store

import (
	"assetmgmt/internal/model"
)

func (s *MemoryStore) CreateReturnRecord(r *model.ReturnRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.returns[r.ID] = r
	return nil
}

func (s *MemoryStore) GetReturnRecord(id string) (*model.ReturnRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.returns[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListReturnRecords() []*model.ReturnRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ReturnRecord, 0, len(s.returns))
	for _, r := range s.returns {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) DeleteReturnRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.returns[id]; !ok {
		return ErrNotFound
	}
	delete(s.returns, id)
	return nil
}
