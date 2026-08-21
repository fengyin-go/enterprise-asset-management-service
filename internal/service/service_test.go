package service

import (
	"testing"

	"assetmgmt/internal/config"
	"assetmgmt/internal/model"
	"assetmgmt/internal/store"
	"assetmgmt/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestCreateAssetRequiresCategory(t *testing.T) {
	s := newTestService()
	_, err := s.CreateAsset(model.Asset{Name: "笔记本", Code: "nb-01", CategoryID: "missing", Price: 100})
	if err == nil {
		t.Fatal("want error for missing category")
	}
}

func TestAllocationStateFlow(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "dev"})
	asset, err := s.CreateAsset(model.Asset{Name: "笔记本", Code: "nb-01", CategoryID: cat.ID, Price: 800000})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	alloc, err := s.CreateAllocation(model.Allocation{AssetID: asset.ID, UserName: "张三", AllocDate: "2026-08-18"})
	if err != nil {
		t.Fatalf("create allocation: %v", err)
	}
	if alloc.Status != model.AllocAllocated {
		t.Fatalf("alloc status = %s", alloc.Status)
	}

	// 资产应变为领用中
	a, _ := s.GetAsset(asset.ID)
	if a.Status != model.AssetInUse {
		t.Fatalf("asset status = %s, want in_use", a.Status)
	}

	// 领用中的资产不能再领用
	if _, err := s.CreateAllocation(model.Allocation{AssetID: asset.ID, UserName: "李四", AllocDate: "2026-08-18"}); err == nil {
		t.Fatal("want error for allocating in-use asset")
	}

	// 归还
	rec, err := s.ReturnAllocation(alloc.ID, "2026-08-19", model.ConditionGood, "")
	if err != nil {
		t.Fatalf("return: %v", err)
	}
	if rec.Condition != model.ConditionGood {
		t.Fatalf("return condition")
	}
	a, _ = s.GetAsset(asset.ID)
	if a.Status != model.AssetIdle {
		t.Fatalf("asset status after return = %s, want idle", a.Status)
	}
	al, _ := s.GetAllocation(alloc.ID)
	if al.Status != model.AllocReturned {
		t.Fatalf("alloc status after return = %s", al.Status)
	}

	// 重复归还
	if _, err := s.ReturnAllocation(alloc.ID, "2026-08-19", model.ConditionGood, ""); err == nil {
		t.Fatal("want error for double return")
	}
}

func TestAllocationOverdue(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "dev"})
	asset, _ := s.CreateAsset(model.Asset{Name: "投影仪", Code: "pj-01", CategoryID: cat.ID, Price: 300000})
	alloc, _ := s.CreateAllocation(model.Allocation{AssetID: asset.ID, UserName: "王五", AllocDate: "2026-08-18"})

	al, err := s.MarkAllocationOverdue(alloc.ID)
	if err != nil {
		t.Fatalf("mark overdue: %v", err)
	}
	if al.Status != model.AllocOverdue {
		t.Fatalf("status = %s, want overdue", al.Status)
	}
	// 已逾期不可再次逾期
	if _, err := s.MarkAllocationOverdue(alloc.ID); err == nil {
		t.Fatal("want error for marking overdue twice")
	}
}

func TestReturnDamagedGoesMaintenance(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "dev"})
	asset, _ := s.CreateAsset(model.Asset{Name: "打印机", Code: "pr-01", CategoryID: cat.ID, Price: 200000})
	alloc, _ := s.CreateAllocation(model.Allocation{AssetID: asset.ID, UserName: "赵六", AllocDate: "2026-08-18"})

	if _, err := s.ReturnAllocation(alloc.ID, "2026-08-19", model.ConditionDamaged, "屏幕破损"); err != nil {
		t.Fatalf("return damaged: %v", err)
	}
	a, _ := s.GetAsset(asset.ID)
	if a.Status != model.AssetMaintenance {
		t.Fatalf("asset status = %s, want maintenance", a.Status)
	}
}

func TestOverview(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "dev"})
	s.CreateAsset(model.Asset{Name: "A", Code: "a-01", CategoryID: cat.ID, Price: 100})
	s.CreateAsset(model.Asset{Name: "B", Code: "b-01", CategoryID: cat.ID, Price: 200})

	ov, err := s.Overview()
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if ov.AssetCount != 2 {
		t.Fatalf("asset count = %d", ov.AssetCount)
	}
	if ov.AssetTotal != 300 {
		t.Fatalf("asset total = %d", ov.AssetTotal)
	}
	if len(ov.CategoryStats) != 1 || ov.CategoryStats[0].Count != 2 || ov.CategoryStats[0].TotalValue != 300 {
		t.Fatalf("category stats = %+v", ov.CategoryStats)
	}
}

func TestStocktakeFlow(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "dev"})
	asset, _ := s.CreateAsset(model.Asset{Name: "显示器", Code: "dp-01", CategoryID: cat.ID, Price: 150000})

	st, err := s.CreateStocktake(model.Stocktake{
		Name: "季度盘点", Date: "2026-08-18",
		Items: []model.StocktakeItem{{AssetID: asset.ID, ActualCount: 1, Status: model.ItemMatched}},
	})
	if err != nil {
		t.Fatalf("create stocktake: %v", err)
	}
	if st.Status != model.StocktakeDraft {
		t.Fatalf("stocktake status = %s", st.Status)
	}
	st, err = s.FinishStocktake(st.ID)
	if err != nil {
		t.Fatalf("finish: %v", err)
	}
	if st.Status != model.StocktakeDone {
		t.Fatalf("status = %s, want done", st.Status)
	}
	if _, err := s.FinishStocktake(st.ID); err == nil {
		t.Fatal("want error finishing twice")
	}
	// 盘点明细资产不存在
	if _, err := s.CreateStocktake(model.Stocktake{Name: "x", Date: "2026-08-18",
		Items: []model.StocktakeItem{{AssetID: "missing", ActualCount: 1}}}); err == nil {
		t.Fatal("want error for missing item asset")
	}
}

// TestAssetDeletionBlockedByOrphanedReturn 覆盖领用单已删除、归还记录仍引用资产
// 的边界：此时 ListAllocations 守卫不再命中，需由 ListReturnRecords 守卫兜底。
func TestAssetDeletionBlockedByOrphanedReturn(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "devices"})
	asset, _ := s.CreateAsset(model.Asset{Name: "手持终端", Code: "terminal-02", CategoryID: cat.ID, Price: 410000})
	alloc, _ := s.CreateAllocation(model.Allocation{AssetID: asset.ID, UserName: "许文", AllocDate: "2026-08-19"})
	returned, err := s.ReturnAllocation(alloc.ID, "2026-08-21", model.ConditionGood, "项目归还")
	if err != nil {
		t.Fatalf("return asset: %v", err)
	}
	// 清除领用单引用，仅保留归还记录指向该资产。
	_ = s.store.DeleteAllocation(alloc.ID)

	if err := s.DeleteAsset(asset.ID); err == nil {
		t.Fatal("asset with orphaned return record was deleted")
	}
	if record, err := s.GetReturnRecord(returned.ID); err != nil || record.AssetID != asset.ID {
		t.Errorf("return history lost asset reference: record=%+v err=%v", record, err)
	}
	ov, _ := s.Overview()
	if ov.AssetCount != 1 || ov.AssetTotal != 410000 {
		t.Errorf("overview dropped historical asset: count=%d total=%d", ov.AssetCount, ov.AssetTotal)
	}
}

// TestAssetDeletionBlockedByStocktake 覆盖资产仅被盘点明细引用时不可删除。
func TestAssetDeletionBlockedByStocktake(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "devices"})
	asset, _ := s.CreateAsset(model.Asset{Name: "手持终端", Code: "terminal-03", CategoryID: cat.ID, Price: 410000})
	if _, err := s.CreateStocktake(model.Stocktake{
		Name: "季度盘点", Date: "2026-08-21",
		Items: []model.StocktakeItem{{AssetID: asset.ID, ActualCount: 1, Status: model.ItemMatched}},
	}); err != nil {
		t.Fatalf("create stocktake: %v", err)
	}

	if err := s.DeleteAsset(asset.ID); err == nil {
		t.Fatal("asset referenced by stocktake was deleted")
	}
	if stored, err := s.GetAsset(asset.ID); err != nil || stored.Status != model.AssetIdle {
		t.Errorf("historical asset missing or changed: asset=%+v err=%v", stored, err)
	}
	ov, _ := s.Overview()
	if ov.AssetCount != 1 || ov.AssetTotal != 410000 {
		t.Errorf("overview dropped historical asset: count=%d total=%d", ov.AssetCount, ov.AssetTotal)
	}
}

func TestAssetDeletionKeepsHistoricalReferencesValid(t *testing.T) {
	s := newTestService()
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "devices"})
	asset, _ := s.CreateAsset(model.Asset{Name: "手持终端", Code: "terminal-01", CategoryID: cat.ID, Price: 410000})
	alloc, _ := s.CreateAllocation(model.Allocation{AssetID: asset.ID, UserName: "许文", AllocDate: "2026-08-19"})
	returned, err := s.ReturnAllocation(alloc.ID, "2026-08-21", model.ConditionGood, "项目归还")
	if err != nil {
		t.Fatalf("return asset: %v", err)
	}

	deleteErr := s.DeleteAsset(asset.ID)
	if deleteErr == nil {
		t.Error("asset with history was deleted")
	}
	stored, getErr := s.GetAsset(asset.ID)
	if getErr != nil || stored.Status != model.AssetIdle {
		t.Errorf("historical asset missing or changed: asset=%+v err=%v", stored, getErr)
	}
	record, recordErr := s.GetReturnRecord(returned.ID)
	if recordErr != nil || record.AssetID != asset.ID {
		t.Errorf("return history lost asset reference: record=%+v err=%v", record, recordErr)
	}
	overview, err := s.Overview()
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if overview.AssetCount != 1 || overview.AssetTotal != 410000 {
		t.Errorf("overview dropped historical asset: count=%d total=%d", overview.AssetCount, overview.AssetTotal)
	}
}
