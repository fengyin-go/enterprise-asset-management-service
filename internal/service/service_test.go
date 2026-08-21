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

type allocationTransitionStore interface {
	UpdateAllocationIfCurrent(a *model.Allocation, expectedStatus string) error
}

type overdueReturnRaceStore struct {
	store.Store
	overdueReady chan struct{}
	returnedDone chan struct{}
	overdueOnce  sync.Once
	returnedOnce sync.Once
}

type returnedTransitionFailureStore struct{ store.Store }

func (s *returnedTransitionFailureStore) UpdateAllocationIfCurrent(a *model.Allocation, expectedStatus string) error {
	if a.Status == model.AllocReturned {
		return store.ErrConflict
	}
	return s.Store.(allocationTransitionStore).UpdateAllocationIfCurrent(a, expectedStatus)
}

func (s *overdueReturnRaceStore) waitAndUpdate(a *model.Allocation, update func(*model.Allocation) error) error {
	snapshot := *a
	switch snapshot.Status {
	case model.AllocOverdue:
		s.overdueOnce.Do(func() { close(s.overdueReady) })
		<-s.returnedDone
		return update(&snapshot)
	case model.AllocReturned:
		<-s.overdueReady
		err := update(&snapshot)
		s.returnedOnce.Do(func() { close(s.returnedDone) })
		return err
	default:
		return update(&snapshot)
	}
}

func (s *overdueReturnRaceStore) UpdateAllocation(a *model.Allocation) error {
	return s.waitAndUpdate(a, s.Store.UpdateAllocation)
}

func (s *overdueReturnRaceStore) UpdateAllocationIfCurrent(a *model.Allocation, expectedStatus string) error {
	return s.waitAndUpdate(a, func(snapshot *model.Allocation) error {
		return s.Store.(allocationTransitionStore).UpdateAllocationIfCurrent(snapshot, expectedStatus)
	})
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

func TestReturnWinsAgainstStaleOverdueTransition(t *testing.T) {
	base := store.NewMemoryStore()
	raceStore := &overdueReturnRaceStore{Store: base, overdueReady: make(chan struct{}), returnedDone: make(chan struct{})}
	s := New(raceStore, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	cat, _ := s.CreateCategory(model.Category{Name: "设备", Code: "devices"})
	asset, _ := s.CreateAsset(model.Asset{Name: "借用相机", Code: "camera-02", CategoryID: cat.ID, Price: 730000})
	alloc, _ := s.CreateAllocation(model.Allocation{AssetID: asset.ID, UserName: "方宁", Department: "市场部", AllocDate: "2026-08-18"})

	var overdueErr, returnErr error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); _, overdueErr = s.MarkAllocationOverdue(alloc.ID) }()
	<-raceStore.overdueReady
	wg.Add(1)
	go func() { defer wg.Done(); _, returnErr = s.ReturnAllocation(alloc.ID, "2026-08-21", model.ConditionGood, "按时交回") }()
	wg.Wait()
	if returnErr != nil {
		t.Fatalf("return should commit: %v", returnErr)
	}
	if overdueErr == nil {
		t.Error("stale overdue transition unexpectedly succeeded")
	}
	storedAlloc, _ := s.GetAllocation(alloc.ID)
	storedAsset, _ := s.GetAsset(asset.ID)
	returns, total, _ := s.ListReturnRecords(model.ReturnFilter{AllocationID: alloc.ID}, 1, 10)
	if storedAlloc.Status != model.AllocReturned || storedAsset.Status != model.AssetIdle || total != 1 || len(returns) != 1 {
		t.Errorf("inconsistent final state allocation=%s asset=%s returns=%d", storedAlloc.Status, storedAsset.Status, total)
	}
	overview, _ := s.Overview()
	if overview.Allocation.Overdue != 0 || overview.Allocation.Returned != 1 {
		t.Errorf("overview kept stale overdue state: %+v", overview.Allocation)
	}

	failureBase := store.NewMemoryStore()
	failureStore := &returnedTransitionFailureStore{Store: failureBase}
	failureSvc := New(failureStore, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	failureCat, _ := failureSvc.CreateCategory(model.Category{Name: "备用设备", Code: "backup"})
	failureAsset, _ := failureSvc.CreateAsset(model.Asset{Name: "备用相机", Code: "camera-03", CategoryID: failureCat.ID, Price: 500000})
	failureAlloc, _ := failureSvc.CreateAllocation(model.Allocation{AssetID: failureAsset.ID, UserName: "周琪", AllocDate: "2026-08-18"})
	if _, err := failureSvc.ReturnAllocation(failureAlloc.ID, "2026-08-21", model.ConditionGood, "交回"); err == nil {
		t.Error("want conditional return conflict")
	}
	failureReturns, failureTotal, _ := failureSvc.ListReturnRecords(model.ReturnFilter{AllocationID: failureAlloc.ID}, 1, 10)
	if failureTotal != 0 || len(failureReturns) != 0 {
		t.Errorf("failed return left ghost record: total=%d", failureTotal)
	}
}
