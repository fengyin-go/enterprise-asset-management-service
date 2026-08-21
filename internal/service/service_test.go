package service

import (
	"sync"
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

func TestAssetReadResultsDoNotPolluteStoredState(t *testing.T) {
	s := newTestService()
	cat, err := s.CreateCategory(model.Category{Name: "设备", Code: "devices"})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	created, err := s.CreateAsset(model.Asset{
		Name: "会议室投影仪", Code: "projector-01", CategoryID: cat.ID,
		Price: 320000, Location: "三楼会议室",
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 1000; i++ {
			created.Price = int64(i + 1)
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 1000; i++ {
			_, _ = s.Overview()
		}
	}()
	close(start)
	wg.Wait()

	created.Name = "临时名称"
	created.Price = 1
	first, err := s.GetAsset(created.ID)
	if err != nil {
		t.Fatalf("get after changing create result: %v", err)
	}
	if first.Name != "会议室投影仪" || first.Price != 320000 {
		t.Fatalf("create result polluted stored asset: %+v", first)
	}

	first.Location = "仓库"
	second, err := s.GetAsset(created.ID)
	if err != nil {
		t.Fatalf("get after changing detail result: %v", err)
	}
	if second.Location != "三楼会议室" {
		t.Fatalf("detail result polluted later request: location=%q", second.Location)
	}

	listed, total, err := s.ListAssets(model.AssetFilter{}, 1, 10)
	if err != nil || total != 1 {
		t.Fatalf("list assets: total=%d err=%v", total, err)
	}
	listed[0].Price = 9
	overview, err := s.Overview()
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if overview.AssetTotal != 320000 {
		t.Fatalf("list result polluted overview total: %d", overview.AssetTotal)
	}
}
