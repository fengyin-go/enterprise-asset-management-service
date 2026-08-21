package store

import (
	"assetmgmt/internal/model"
)

func (s *MemoryStore) CreateAsset(a *model.Asset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.assets {
		if exist.Code == a.Code {
			return ErrConflict
		}
	}
	s.assets[a.ID] = a
	return nil
}

func (s *MemoryStore) GetAsset(id string) (*model.Asset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.assets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) GetAssetByCode(code string) (*model.Asset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.assets {
		if a.Code == code {
			return a, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListAssets() []*model.Asset {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Asset, 0, len(s.assets))
	for _, a := range s.assets {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) UpdateAsset(a *model.Asset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.assets[a.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.assets {
		if exist.ID != a.ID && exist.Code == a.Code {
			return ErrConflict
		}
	}
	s.assets[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteAsset(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.assets[id]; !ok {
		return ErrNotFound
	}
	delete(s.assets, id)
	return nil
}
