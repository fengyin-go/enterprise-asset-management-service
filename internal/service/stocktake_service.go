package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

func (s *Service) CreateStocktake(input model.Stocktake) (*model.Stocktake, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	// 明细资产存在性校验
	for _, it := range input.Items {
		if _, err := s.store.GetAsset(it.AssetID); err != nil {
			return nil, model.NewValidationError("items", "盘点明细资产不存在: "+it.AssetID)
		}
	}
	now := time.Now()
	st := &model.Stocktake{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Date:      input.Date,
		Status:    model.StocktakeDraft,
		Items:     input.Items,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateStocktake(st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Service) GetStocktake(id string) (*model.Stocktake, error) {
	return s.store.GetStocktake(id)
}

func (s *Service) ListStocktakes(page, size int) ([]*model.Stocktake, int, error) {
	all := s.store.ListStocktakes()
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []*model.Stocktake{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *Service) FinishStocktake(id string) (*model.Stocktake, error) {
	st, err := s.store.GetStocktake(id)
	if err != nil {
		return nil, err
	}
	if st.Status == model.StocktakeDone {
		return nil, model.NewValidationError("status", "盘点已完成")
	}
	st.Status = model.StocktakeDone
	st.UpdatedAt = time.Now()
	if err := s.store.UpdateStocktake(st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Service) DeleteStocktake(id string) error {
	return s.store.DeleteStocktake(id)
}
