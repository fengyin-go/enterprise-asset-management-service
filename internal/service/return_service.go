package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

// ReturnAllocation 执行归还：创建归还记录、关闭领用单、联动资产状态。
func (s *Service) ReturnAllocation(allocationID, returnDate, condition, remark string) (*model.ReturnRecord, error) {
	alloc, err := s.store.GetAllocation(allocationID)
	if err != nil {
		return nil, err
	}
	if alloc.Status == model.AllocReturned {
		return nil, model.NewValidationError("allocation_id", "该领用单已归还")
	}
	asset, err := s.store.GetAsset(alloc.AssetID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	rec := &model.ReturnRecord{
		ID:           idgen.Hex(),
		AllocationID: allocationID,
		AssetID:      alloc.AssetID,
		ReturnDate:   returnDate,
		Condition:    condition,
		Remark:       remark,
		CreatedAt:    now,
	}
	if err := rec.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateReturnRecord(rec); err != nil {
		return nil, err
	}
	alloc.Status = model.AllocReturned
	alloc.UpdatedAt = now
	if err := s.store.UpdateAllocation(alloc); err != nil {
		return nil, err
	}
	if condition == model.ConditionDamaged {
		asset.Status = model.AssetMaintenance
	} else {
		asset.Status = model.AssetIdle
	}
	asset.UpdatedAt = now
	if err := s.store.UpdateAsset(asset); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *Service) GetReturnRecord(id string) (*model.ReturnRecord, error) {
	return s.store.GetReturnRecord(id)
}

func (s *Service) ListReturnRecords(filter model.ReturnFilter, page, size int) ([]*model.ReturnRecord, int, error) {
	all := s.store.ListReturnRecords()
	matched := make([]*model.ReturnRecord, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ReturnRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
