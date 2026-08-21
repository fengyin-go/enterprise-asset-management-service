package store

import (
	"time"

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
	// 返回拷贝：调用方拿到的是独立副本，无法绕过锁直接改库内对象，杜绝跨方法的竞态。
	cp := *a
	return &cp, nil
}

// TransitionAssetStatus 原子地把资产从 fromStatus 迁移到 toStatus 并写入 now。
// 读-检-写在同一把锁内完成；状态不匹配返回 ErrConcurrentUpdate，记录不存在返回 ErrNotFound，
// 返回拷贝避免锁外改库内状态。归还时据此 in_use → idle/maintenance，并发归还中只有率先到达者能通过。
func (s *MemoryStore) TransitionAssetStatus(id, fromStatus, toStatus string, now time.Time) (*model.Asset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.assets[id]
	if !ok {
		return nil, ErrNotFound
	}
	if a.Status != fromStatus {
		return nil, ErrConcurrentUpdate
	}
	a.Status = toStatus
	a.UpdatedAt = now
	cp := *a
	return &cp, nil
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
