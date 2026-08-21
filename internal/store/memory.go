package store

import (
	"sync"

	"assetmgmt/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	categories  map[string]*model.Category
	assets      map[string]*model.Asset
	allocations map[string]*model.Allocation
	returns     map[string]*model.ReturnRecord
	stocktakes  map[string]*model.Stocktake
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		categories:  make(map[string]*model.Category),
		assets:      make(map[string]*model.Asset),
		allocations: make(map[string]*model.Allocation),
		returns:     make(map[string]*model.ReturnRecord),
		stocktakes:  make(map[string]*model.Stocktake),
	}
}

var _ Store = (*MemoryStore)(nil)
