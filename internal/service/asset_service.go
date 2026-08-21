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
	// 先组装待写入状态，等 store 校验通过后再落库，避免失败请求污染账面数据。
	updated := *exist
	updated.Name = input.Name
	updated.Code = input.Code
	updated.CategoryID = input.CategoryID
	updated.Price = input.Price
	updated.PurchaseDate = input.PurchaseDate
	updated.Location = input.Location
	updated.Description = input.Description
	updated.Status = input.Status
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateAsset(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) DeleteAsset(id string) error {
	asset, err := s.store.GetAsset(id)
	if err != nil {
		return err
	}
	if asset.Status == model.AssetInUse {
		return model.NewValidationError("status", "资产领用中，无法删除")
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
