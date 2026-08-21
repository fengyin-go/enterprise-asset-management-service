package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

// ReturnAllocation 执行归还：创建归还记录、关闭领用单、联动资产状态。
//
// 并发归还的关键在于「校验→关闭领用单」必须原子，否则两个请求会同时读到
// allocated/overdue 状态、双双创建归还记录（财务按重复记录入账）。这里用
// TransitionAllocation 这个「读-检-写」在同一把锁内完成的 CAS 当作闸口：
// 只有率先到达的请求能把领用单迁到 returned，其余请求拿到 ErrConcurrentUpdate，
// 直接返回 409，不再写任何数据。
func (s *Service) ReturnAllocation(allocationID, returnDate, condition, remark string) (*model.ReturnRecord, error) {
	// 1) 只读快照：做存在性、资产关联、归还字段等校验。这里不持有任何写锁，
	//    拿到的是存储对象的拷贝，校验阶段改它不会影响库内状态。
	alloc, err := s.store.GetAllocation(allocationID)
	if err != nil {
		return nil, err
	}
	if alloc.Status == model.AllocReturned {
		return nil, model.NewValidationError("allocation_id", "该领用单已归还")
	}
	if !model.CanTransitionAllocation(alloc.Status, model.AllocReturned) {
		return nil, model.NewValidationError("status", "当前领用状态不可归还")
	}
	asset, err := s.store.GetAsset(alloc.AssetID)
	if err != nil {
		return nil, err
	}
	// 归还记录只依赖领用单与入参，先做字段校验，避免 CAS 通过后才发现入参非法。
	rec := &model.ReturnRecord{
		ID:           idgen.Hex(),
		AllocationID: allocationID,
		AssetID:      alloc.AssetID,
		ReturnDate:   returnDate,
		Condition:    condition,
		Remark:       remark,
	}
	if err := rec.Validate(); err != nil {
		return nil, err
	}

	// 预先决定资产目标状态，确保 CAS 一旦通过就用同一个 now 落库，避免分叉。
	targetStatus := model.AssetIdle
	if rec.Condition == model.ConditionDamaged {
		targetStatus = model.AssetMaintenance
	}

	// 2) 闸口：原子地把领用单从当前状态迁到 returned。并发归还时只有一个请求成功。
	now := time.Now()
	if _, err := s.store.TransitionAllocation(allocationID, alloc.Status, model.AllocReturned, now); err != nil {
		// 并发请求抢先归还了——交给 handler 映射为 409，避免入两条归还记录。
		return nil, err
	}

	// 3) 闸口已过，归还记录与资产状态只可能由本请求写入；用同一个 now 保持时间一致。
	rec.CreatedAt = now
	if err := s.store.CreateReturnRecord(rec); err != nil {
		return nil, err
	}
	// 资产状态用 CAS（in_use → idle/maintenance）迁移：即便领用单已独占关闭，
	// 资产仍可能被其他业务并发改动，用状态前置条件保证不会覆盖成错误状态。
	if _, err := s.store.TransitionAssetStatus(asset.ID, model.AssetInUse, targetStatus, now); err != nil {
		// 资产已不在 in_use（例如被并发流转）时，领用单本身已正确关闭，归还记录已落库，
		// 不让资产状态冲突吞掉归还结果——记录已生效，仅资产联动未能完成。
		s.log.Warnf("归还 %s：资产 %s 状态迁移失败（%v），领用单与归还记录已生效", allocationID, asset.ID, err)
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
