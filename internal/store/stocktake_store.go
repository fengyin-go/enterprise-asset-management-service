package store

import (
	"assetmgmt/internal/model"
)

func (s *MemoryStore) CreateStocktake(st *model.Stocktake) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stocktakes[st.ID] = st
	return nil
}

func (s *MemoryStore) GetStocktake(id string) (*model.Stocktake, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.stocktakes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return st, nil
}

func (s *MemoryStore) ListStocktakes() []*model.Stocktake {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Stocktake, 0, len(s.stocktakes))
	for _, st := range s.stocktakes {
		list = append(list, st)
	}
	return list
}

func (s *MemoryStore) UpdateStocktake(st *model.Stocktake) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.stocktakes[st.ID]; !ok {
		return ErrNotFound
	}
	s.stocktakes[st.ID] = st
	return nil
}

func (s *MemoryStore) DeleteStocktake(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.stocktakes[id]; !ok {
		return ErrNotFound
	}
	delete(s.stocktakes, id)
	return nil
}
