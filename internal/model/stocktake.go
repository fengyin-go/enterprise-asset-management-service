package model

import (
	"strings"
	"time"
)

const (
	StocktakeDraft = "draft"
	StocktakeDone  = "done"

	ItemMatched = "matched"
	ItemMissing = "missing"
	ItemDamaged = "damaged"
)

type StocktakeItem struct {
	AssetID     string `json:"asset_id"`
	ActualCount int    `json:"actual_count"`
	Status      string `json:"status"`
}

type Stocktake struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Date      string          `json:"date"`
	Status    string          `json:"status"`
	Items     []StocktakeItem `json:"items"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (s *Stocktake) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	s.Date = strings.TrimSpace(s.Date)
	if s.Name == "" {
		return NewValidationError("name", "盘点名称不能为空")
	}
	if s.Date == "" {
		return NewValidationError("date", "盘点日期不能为空")
	}
	if s.Status == "" {
		s.Status = StocktakeDraft
	}
	if s.Status != StocktakeDraft && s.Status != StocktakeDone {
		return NewValidationError("status", "盘点状态不合法")
	}
	for i := range s.Items {
		s.Items[i].AssetID = strings.TrimSpace(s.Items[i].AssetID)
		if s.Items[i].AssetID == "" {
			return NewValidationError("items", "盘点明细资产不能为空")
		}
		if s.Items[i].Status == "" {
			s.Items[i].Status = ItemMatched
		}
		if s.Items[i].Status != ItemMatched && s.Items[i].Status != ItemMissing && s.Items[i].Status != ItemDamaged {
			return NewValidationError("items", "盘点明细状态不合法")
		}
	}
	return nil
}
