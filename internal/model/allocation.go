package model

import (
	"strings"
	"time"
)

const (
	AllocAllocated = "allocated"
	AllocReturned  = "returned"
	AllocOverdue   = "overdue"
)

var allocationTransitions = map[string]map[string]bool{
	AllocAllocated: {AllocReturned: true, AllocOverdue: true},
	AllocOverdue:   {AllocReturned: true},
}

// CanTransitionAllocation 校验领用状态机的合法流转。
func CanTransitionAllocation(from, to string) bool {
	if m, ok := allocationTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Allocation struct {
	ID             string    `json:"id"`
	AssetID        string    `json:"asset_id"`
	UserName       string    `json:"user_name"`
	Department     string    `json:"department"`
	AllocDate      string    `json:"alloc_date"`
	ExpectedReturn string    `json:"expected_return"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (a *Allocation) Validate() error {
	a.AssetID = strings.TrimSpace(a.AssetID)
	a.UserName = strings.TrimSpace(a.UserName)
	a.Department = strings.TrimSpace(a.Department)
	a.AllocDate = strings.TrimSpace(a.AllocDate)
	a.ExpectedReturn = strings.TrimSpace(a.ExpectedReturn)
	if a.AssetID == "" {
		return NewValidationError("asset_id", "领用资产不能为空")
	}
	if a.UserName == "" {
		return NewValidationError("user_name", "领用人不能为空")
	}
	if a.AllocDate == "" {
		return NewValidationError("alloc_date", "领用日期不能为空")
	}
	if a.Status == "" {
		a.Status = AllocAllocated
	}
	switch a.Status {
	case AllocAllocated, AllocReturned, AllocOverdue:
	default:
		return NewValidationError("status", "领用状态不合法")
	}
	return nil
}

type AllocationFilter struct {
	AssetID    string
	Status     string
	UserName   string
	Department string
}

func (f AllocationFilter) Match(a *Allocation) bool {
	if f.AssetID != "" && a.AssetID != f.AssetID {
		return false
	}
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.UserName != "" && !strings.Contains(strings.ToLower(a.UserName), strings.ToLower(strings.TrimSpace(f.UserName))) {
		return false
	}
	if f.Department != "" && a.Department != f.Department {
		return false
	}
	return true
}
