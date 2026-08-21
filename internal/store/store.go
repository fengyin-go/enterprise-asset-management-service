// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"assetmgmt/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateCategory(c *model.Category) error
	GetCategory(id string) (*model.Category, error)
	ListCategories() []*model.Category
	UpdateCategory(c *model.Category) error
	DeleteCategory(id string) error

	CreateAsset(a *model.Asset) error
	GetAsset(id string) (*model.Asset, error)
	GetAssetByCode(code string) (*model.Asset, error)
	ListAssets() []*model.Asset
	UpdateAsset(a *model.Asset) error
	DeleteAsset(id string) error

	CreateAllocation(a *model.Allocation) error
	GetAllocation(id string) (*model.Allocation, error)
	ListAllocations() []*model.Allocation
	UpdateAllocation(a *model.Allocation) error
	// UpdateAllocationIfCurrent 仅当领用单当前状态与 expectedStatus 一致时才写入更新，
	// 否则返回 ErrConflict。整个「比较并替换」在锁内完成，用于消除并发状态流转的竞态。
	UpdateAllocationIfCurrent(a *model.Allocation, expectedStatus string) error
	DeleteAllocation(id string) error

	CreateReturnRecord(r *model.ReturnRecord) error
	GetReturnRecord(id string) (*model.ReturnRecord, error)
	ListReturnRecords() []*model.ReturnRecord
	DeleteReturnRecord(id string) error

	CreateStocktake(s *model.Stocktake) error
	GetStocktake(id string) (*model.Stocktake, error)
	ListStocktakes() []*model.Stocktake
	UpdateStocktake(s *model.Stocktake) error
	DeleteStocktake(id string) error
}
