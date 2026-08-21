package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

// ReturnAllocation 执行归还：关闭领用单、创建归还记录、联动资产状态。
//
// 为消除与「标记逾期」并发的竞态，归还需以条件提交先声明领用单状态：
// 仅当领用单当前状态与读取快照一致时才将其流转为 returned。一旦状态声明成功，
// 归还即被视为最终事实；任何并发的逾期提交都会因期望值失配而失败，且不会覆盖归还。
// 归还记录与资产状态只在状态声明成功之后落库，避免冲突时残留无效归还记录。
func (s *Service) ReturnAllocation(allocationID, returnDate, condition, remark string) (*model.ReturnRecord, error) {
	alloc, err := s.store.GetAllocation(allocationID)
	if err != nil {
		return nil, err
	}
	if alloc.Status == model.AllocReturned {
		return nil, model.NewValidationError("allocation_id", "该领用单已归还")
	}
	if !model.CanTransitionAllocation(alloc.Status, model.AllocReturned) {
		return nil, model.NewValidationError("status", "当前状态不可归还")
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
	// 先以读取快照状态为期望值条件提交领用单为 returned；与标记逾期的并发提交中，
	// 先成功提交的一方胜出，最终状态以其为准。
	expected := alloc.Status
	updated := *alloc
	updated.Status = model.AllocReturned
	updated.UpdatedAt = now
	if err := s.store.UpdateAllocationIfCurrent(&updated, expected); err != nil {
		return nil, err
	}
	// 状态声明成功后再落库归还记录与资产状态，确保不会因状态冲突而残留无效归还记录。
	if err := s.store.CreateReturnRecord(rec); err != nil {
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
