package store

import (
	"time"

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
	// 返回拷贝：调用方拿到的是独立副本，无法绕过锁直接改库内对象，杜绝跨方法的竞态。
	cp := *a
	return &cp, nil
}

// TransitionAllocation 原子地完成领用单状态迁移：读-检-写在同一把锁内一次完成。
// 状态当前值不等于 fromStatus（典型场景是并发归还时已被另一请求改为 returned）时，
// 返回 ErrConcurrentUpdate，从而保证同一领用单的归还只生效一次。
func (s *MemoryStore) TransitionAllocation(id, fromStatus, toStatus string, now time.Time) (*model.Allocation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.allocations[id]
	if !ok {
		return nil, ErrNotFound
	}
	if a.Status != fromStatus {
		// 状态已被并发请求改写——这是本次并发归还只能生效一次的关键闸口。
		return nil, ErrConcurrentUpdate
	}
	a.Status = toStatus
	a.UpdatedAt = now
	cp := *a
	return &cp, nil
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
