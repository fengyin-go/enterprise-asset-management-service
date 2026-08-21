// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"
	"time"

	"assetmgmt/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")

	// ErrConcurrentUpdate 表示并发更新未通过乐观锁校验——并发请求抢先改动了同一条记录，
	// 调用方应把它映射为 409，保证同一笔业务（如归还）只生效一次。
	ErrConcurrentUpdate = errors.New("并发更新冲突，请重试")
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
	DeleteAllocation(id string) error
	// TransitionAllocation 原子地把领用单从 fromStatus 迁移到 toStatus 并写入 now。
	// 整个「读-检-写」在同一把锁内完成：状态不匹配返回 ErrConcurrentUpdate，
	// 记录不存在返回 ErrNotFound。返回的是存储内对象的拷贝，调用方无法绕过锁改库内状态。
	TransitionAllocation(id, fromStatus, toStatus string, now time.Time) (*model.Allocation, error)

	CreateReturnRecord(r *model.ReturnRecord) error
	GetReturnRecord(id string) (*model.ReturnRecord, error)
	ListReturnRecords() []*model.ReturnRecord
	DeleteReturnRecord(id string) error
	// TransitionAssetStatus 原子地把资产从 fromStatus 迁移到 toStatus 并写入 now。
	// 语义同 TransitionAllocation：状态不匹配返回 ErrConcurrentUpdate，记录不存在返回 ErrNotFound，
	// 返回拷贝避免锁外改库内状态。
	TransitionAssetStatus(id, fromStatus, toStatus string, now time.Time) (*model.Asset, error)

	CreateStocktake(s *model.Stocktake) error
	GetStocktake(id string) (*model.Stocktake, error)
	ListStocktakes() []*model.Stocktake
	UpdateStocktake(s *model.Stocktake) error
	DeleteStocktake(id string) error
}
