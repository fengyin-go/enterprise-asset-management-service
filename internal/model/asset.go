package model

import (
	"strings"
	"time"
)

const (
	AssetIdle        = "idle"
	AssetInUse       = "in_use"
	AssetScrapped    = "scrapped"
	AssetMaintenance = "maintenance"
)

type Asset struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	CategoryID   string    `json:"category_id"`
	Price        int64     `json:"price"`
	PurchaseDate string    `json:"purchase_date"`
	Location     string    `json:"location"`
	Description  string    `json:"description"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (a *Asset) Validate() error {
	a.Name = strings.TrimSpace(a.Name)
	a.Code = strings.TrimSpace(a.Code)
	a.CategoryID = strings.TrimSpace(a.CategoryID)
	a.Location = strings.TrimSpace(a.Location)
	a.Description = strings.TrimSpace(a.Description)
	a.PurchaseDate = strings.TrimSpace(a.PurchaseDate)
	if a.Name == "" {
		return NewValidationError("name", "资产名称不能为空")
	}
	if a.Code == "" {
		return NewValidationError("code", "资产编码不能为空")
	}
	if a.CategoryID == "" {
		return NewValidationError("category_id", "所属分类不能为空")
	}
	if a.Price < 0 {
		return NewValidationError("price", "资产价格不能为负")
	}
	if a.Status == "" {
		a.Status = AssetIdle
	}
	switch a.Status {
	case AssetIdle, AssetInUse, AssetScrapped, AssetMaintenance:
	default:
		return NewValidationError("status", "资产状态不合法")
	}
	return nil
}

type AssetFilter struct {
	CategoryID string
	Status     string
	Location   string
	Keyword    string
}

func (f AssetFilter) Match(a *Asset) bool {
	if f.CategoryID != "" && a.CategoryID != f.CategoryID {
		return false
	}
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.Location != "" && a.Location != f.Location {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Name), k) &&
			!strings.Contains(strings.ToLower(a.Code), k) {
			return false
		}
	}
	return true
}
