package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/internal/store"
	"assetmgmt/pkg/idgen"
)

func (s *Service) CreateAsset(input model.Asset) (*model.Asset, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCategory(input.CategoryID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("category_id", "所属分类不存在")
		}
		return nil, err
	}
	now := time.Now()
	a := &model.Asset{
		ID:           idgen.Hex(),
		Name:         input.Name,
		Code:         input.Code,
		CategoryID:   input.CategoryID,
		Price:        input.Price,
		PurchaseDate: input.PurchaseDate,
		Location:     input.Location,
		Description:  input.Description,
		Status:       input.Status,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateAsset(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAsset(id string) (*model.Asset, error) {
	return s.store.GetAsset(id)
}

func (s *Service) GetAssetByCode(code string) (*model.Asset, error) {
	return s.store.GetAssetByCode(code)
}

func (s *Service) ListAssets(filter model.AssetFilter, page, size int) ([]*model.Asset, int, error) {
	all := s.store.ListAssets()
	matched := make([]*model.Asset, 0, len(all))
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
		return []*model.Asset{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAsset(id string, input model.Asset) (*model.Asset, error) {
	exist, err := s.store.GetAsset(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCategory(input.CategoryID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("category_id", "所属分类不存在")
		}
		return nil, err
	}
	exist.Name = input.Name
	exist.Code = input.Code
	exist.CategoryID = input.CategoryID
	exist.Price = input.Price
	exist.PurchaseDate = input.PurchaseDate
	exist.Location = input.Location
	exist.Description = input.Description
	exist.Status = input.Status
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateAsset(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteAsset(id string) error {
	asset, err := s.store.GetAsset(id)
	if err != nil {
		return err
	}
	if asset.Status == model.AssetInUse {
		return model.NewValidationError("status", "资产领用中，无法删除")
	}
	// 历史账保留：被领用、归还或盘点记录引用的资产硬删除后会留下断链引用，
	// 详情查询失败、概览统计少算，因此禁止删除。
	for _, a := range s.store.ListAllocations() {
		if a.AssetID == id {
			return model.NewValidationError("asset_id", "资产存在领用记录，无法删除")
		}
	}
	for _, r := range s.store.ListReturnRecords() {
		if r.AssetID == id {
			return model.NewValidationError("asset_id", "资产存在归还记录，无法删除")
		}
	}
	for _, st := range s.store.ListStocktakes() {
		for _, it := range st.Items {
			if it.AssetID == id {
				return model.NewValidationError("asset_id", "资产存在盘点记录，无法删除")
			}
		}
	}
	return s.store.DeleteAsset(id)
}

// RepairAsset 将维护中的资产修复回空闲状态。
func (s *Service) RepairAsset(id string) (*model.Asset, error) {
	a, err := s.store.GetAsset(id)
	if err != nil {
		return nil, err
	}
	if a.Status != model.AssetMaintenance {
		return nil, model.NewValidationError("status", "仅维护中的资产可修复")
	}
	a.Status = model.AssetIdle
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateAsset(a); err != nil {
		return nil, err
	}
	return a, nil
}

// ScrapAsset 将空闲或维护中的资产报废。
func (s *Service) ScrapAsset(id string) (*model.Asset, error) {
	a, err := s.store.GetAsset(id)
	if err != nil {
		return nil, err
	}
	if a.Status == model.AssetInUse {
		return nil, model.NewValidationError("status", "领用中的资产不可报废")
	}
	a.Status = model.AssetScrapped
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateAsset(a); err != nil {
		return nil, err
	}
	return a, nil
}
