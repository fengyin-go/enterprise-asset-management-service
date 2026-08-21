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

// UpdateAllocationIfCurrent 仅当存储中领用单的当前状态等于 expectedStatus 时才写入更新，
// 否则返回 ErrConflict。比较与替换在同一把锁内完成，用于并发状态流转下的乐观锁控制：
// 调用方先读取领用单快照，基于快照状态完成状态机校验后再以快照状态为期望值提交，
// 任何在读取与提交之间发生的并发状态变更都会让期望值失配而提交失败。
func (s *MemoryStore) UpdateAllocationIfCurrent(a *model.Allocation, expectedStatus string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.allocations[a.ID]
	if !ok {
		return ErrNotFound
	}
	if cur.Status != expectedStatus {
		return ErrConflict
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
