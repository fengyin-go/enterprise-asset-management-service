package model

import (
	"strings"
	"time"
)

const (
	ConditionGood    = "good"
	ConditionDamaged = "damaged"
)

type ReturnRecord struct {
	ID           string    `json:"id"`
	AllocationID string    `json:"allocation_id"`
	AssetID      string    `json:"asset_id"`
	ReturnDate   string    `json:"return_date"`
	Condition    string    `json:"condition"`
	Remark       string    `json:"remark"`
	CreatedAt    time.Time `json:"created_at"`
}

func (r *ReturnRecord) Validate() error {
	r.AllocationID = strings.TrimSpace(r.AllocationID)
	r.AssetID = strings.TrimSpace(r.AssetID)
	r.ReturnDate = strings.TrimSpace(r.ReturnDate)
	r.Condition = strings.TrimSpace(r.Condition)
	r.Remark = strings.TrimSpace(r.Remark)
	if r.AllocationID == "" {
		return NewValidationError("allocation_id", "领用单不能为空")
	}
	if r.AssetID == "" {
		return NewValidationError("asset_id", "归还资产不能为空")
	}
	if r.ReturnDate == "" {
		return NewValidationError("return_date", "归还日期不能为空")
	}
	if r.Condition == "" {
		r.Condition = ConditionGood
	}
	if r.Condition != ConditionGood && r.Condition != ConditionDamaged {
		return NewValidationError("condition", "归还状态不合法")
	}
	return nil
}

type ReturnFilter struct {
	AllocationID string
	AssetID      string
	Condition    string
}

func (f ReturnFilter) Match(r *ReturnRecord) bool {
	if f.AllocationID != "" && r.AllocationID != f.AllocationID {
		return false
	}
	if f.AssetID != "" && r.AssetID != f.AssetID {
		return false
	}
	if f.Condition != "" && r.Condition != f.Condition {
		return false
	}
	return true
}
