package model

import (
	"strings"
	"time"
)

const (
	CategoryActive   = "active"
	CategoryDisabled = "disabled"
)

type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	ParentID  string    `json:"parent_id,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Category) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.Code = strings.TrimSpace(c.Code)
	c.ParentID = strings.TrimSpace(c.ParentID)
	if c.Name == "" {
		return NewValidationError("name", "分类名称不能为空")
	}
	if c.Code == "" {
		return NewValidationError("code", "分类编码不能为空")
	}
	if c.Status == "" {
		c.Status = CategoryActive
	}
	if c.Status != CategoryActive && c.Status != CategoryDisabled {
		return NewValidationError("status", "分类状态不合法")
	}
	return nil
}

type CategoryFilter struct {
	ParentID string
	Status   string
	Keyword  string
}

func (f CategoryFilter) Match(c *Category) bool {
	if f.ParentID != "" && c.ParentID != f.ParentID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) &&
			!strings.Contains(strings.ToLower(c.Code), k) {
			return false
		}
	}
	return true
}
