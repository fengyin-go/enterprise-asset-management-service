package service

import (
	"sort"
	"time"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/idgen"
)

func (s *Service) CreateCategory(input model.Category) (*model.Category, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	c := &model.Category{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Code:      input.Code,
		ParentID:  input.ParentID,
		Status:    input.Status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateCategory(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCategory(id string) (*model.Category, error) {
	return s.store.GetCategory(id)
}

func (s *Service) ListCategories(filter model.CategoryFilter, page, size int) ([]*model.Category, int, error) {
	all := s.store.ListCategories()
	matched := make([]*model.Category, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.Before(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Category{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCategory(id string, input model.Category) (*model.Category, error) {
	exist, err := s.store.GetCategory(id)
	if err != nil {
		return nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	// 先组装待写入状态，等 store 校验通过后再落库，避免失败请求污染账面数据。
	updated := *exist
	updated.Name = input.Name
	updated.Code = input.Code
	updated.ParentID = input.ParentID
	updated.Status = input.Status
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateCategory(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) DeleteCategory(id string) error {
	return s.store.DeleteCategory(id)
}
