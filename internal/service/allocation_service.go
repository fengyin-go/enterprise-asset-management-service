package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

func (s *Service) CreateAllocation(input model.Allocation) (*model.Allocation, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	asset, err := s.store.GetAsset(input.AssetID)
	if err != nil {
		return nil, err
	}
	if asset.Status != model.AssetIdle {
		return nil, model.NewValidationError("asset_id", "资产当前不可领用")
	}
	now := time.Now()
	alloc := &model.Allocation{
		ID:             idgen.Hex(),
		AssetID:        input.AssetID,
		UserName:       input.UserName,
		Department:     input.Department,
		AllocDate:      input.AllocDate,
		ExpectedReturn: input.ExpectedReturn,
		Status:         model.AllocAllocated,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateAllocation(alloc); err != nil {
		return nil, err
	}
	asset.Status = model.AssetInUse
	asset.UpdatedAt = now
	if err := s.store.UpdateAsset(asset); err != nil {
		return nil, err
	}
	return alloc, nil
}

func (s *Service) GetAllocation(id string) (*model.Allocation, error) {
	return s.store.GetAllocation(id)
}

func (s *Service) ListAllocations(filter model.AllocationFilter, page, size int) ([]*model.Allocation, int, error) {
	all := s.store.ListAllocations()
	matched := make([]*model.Allocation, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Allocation{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) MarkAllocationOverdue(allocationID string) (*model.Allocation, error) {
	alloc, err := s.store.GetAllocation(allocationID)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionAllocation(alloc.Status, model.AllocOverdue) {
		return nil, model.NewValidationError("status", "当前状态不可标记逾期")
	}
	// 以读取时的快照状态为期望值做条件提交：若在读取与提交之间归还操作已先行落库，
	// 领用单状态已变为 returned，期望值失配，本次逾期提交失败而非覆盖已完成的归还。
	expected := alloc.Status
	now := time.Now()
	updated := *alloc
	updated.Status = model.AllocOverdue
	updated.UpdatedAt = now
	if err := s.store.UpdateAllocationIfCurrent(&updated, expected); err != nil {
		return nil, err
	}
	return &updated, nil
}
