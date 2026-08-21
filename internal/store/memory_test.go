package store

import (
	"sync"
	"testing"
	"time"

	"assetmgmt/internal/model"
)

func testCategory(id, code string) *model.Category {
	return &model.Category{ID: id, Name: "办公设备", Code: code, Status: model.CategoryActive}
}

func testAsset(id, code, catID string) *model.Asset {
	return &model.Asset{ID: id, Name: "笔记本", Code: code, CategoryID: catID, Price: 800000, Status: model.AssetIdle}
}

func testAllocation(id, assetID string) *model.Allocation {
	return &model.Allocation{ID: id, AssetID: assetID, UserName: "张三", AllocDate: "2026-08-18", Status: model.AllocAllocated}
}

func TestCategoryCRUD(t *testing.T) {
	s := NewMemoryStore()
	c := testCategory("c1", "office")
	if err := s.CreateCategory(c); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateCategory(testCategory("c2", "office")); err != ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
	if _, err := s.GetCategory("nope"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	c.Name = "办公用品"
	if err := s.UpdateCategory(c); err != nil {
		t.Fatalf("update: %v", err)
	}
	if len(s.ListCategories()) != 1 {
		t.Fatalf("list len = %d", len(s.ListCategories()))
	}
	if err := s.DeleteCategory("c1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetCategory("c1"); err != ErrNotFound {
		t.Fatalf("want not found after delete, got %v", err)
	}
}

func TestAssetCRUD(t *testing.T) {
	s := NewMemoryStore()
	a := testAsset("a1", "nb-01", "c1")
	if err := s.CreateAsset(a); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateAsset(testAsset("a2", "nb-01", "c1")); err != ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
	got, err := s.GetAssetByCode("nb-01")
	if err != nil || got.ID != "a1" {
		t.Fatalf("get by code: %v %v", got, err)
	}
	if _, err := s.GetAssetByCode("missing"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	if err := s.DeleteAsset("a1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestAllocationStore(t *testing.T) {
	s := NewMemoryStore()
	al := testAllocation("al1", "a1")
	if err := s.CreateAllocation(al); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetAllocation("al1")
	if err != nil || got.UserName != "张三" {
		t.Fatalf("get: %v %v", got, err)
	}
	if len(s.ListAllocations()) != 1 {
		t.Fatalf("list len")
	}
	al.Status = model.AllocReturned
	if err := s.UpdateAllocation(al); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteAllocation("al1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestTransitionAllocationAtomicity 验证「读-检-写」原子性：并发迁移同一领用单状态时，
// 只有一个请求成功，其余拿到 ErrConcurrentUpdate，杜绝并发归还写入两条记录。
func TestTransitionAllocationAtomicity(t *testing.T) {
	s := NewMemoryStore()
	s.CreateAllocation(testAllocation("al1", "a1"))
	now := time.Now()

	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	// 用栅栏把两个 goroutine 同时放行，制造最大并发竞态。
	start := make(chan struct{})
	for i := range errs {
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = s.TransitionAllocation("al1", model.AllocAllocated, model.AllocReturned, now)
		}(i)
	}
	close(start)
	wg.Wait()

	ok, conflict := 0, 0
	for _, err := range errs {
		switch err {
		case nil:
			ok++
		case ErrConcurrentUpdate:
			conflict++
		default:
			t.Fatalf("unexpected err: %v", err)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Fatalf("want exactly one success and one conflict, got ok=%d conflict=%d", ok, conflict)
	}
	got, _ := s.GetAllocation("al1")
	if got.Status != model.AllocReturned {
		t.Fatalf("status = %s, want returned", got.Status)
	}
}

func TestReturnStore(t *testing.T) {
	s := NewMemoryStore()
	r := &model.ReturnRecord{ID: "r1", AllocationID: "al1", AssetID: "a1", ReturnDate: "2026-08-19", Condition: model.ConditionGood}
	if err := s.CreateReturnRecord(r); err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(s.ListReturnRecords()) != 1 {
		t.Fatalf("list len")
	}
	if err := s.DeleteReturnRecord("r1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestStocktakeStore(t *testing.T) {
	s := NewMemoryStore()
	st := &model.Stocktake{ID: "st1", Name: "年度盘点", Date: "2026-08-18", Status: model.StocktakeDraft,
		Items: []model.StocktakeItem{{AssetID: "a1", ActualCount: 1, Status: model.ItemMatched}}}
	if err := s.CreateStocktake(st); err != nil {
		t.Fatalf("create: %v", err)
	}
	st.Status = model.StocktakeDone
	if err := s.UpdateStocktake(st); err != nil {
		t.Fatalf("update: %v", err)
	}
	if len(s.ListStocktakes()) != 1 {
		t.Fatalf("list len")
	}
	if err := s.DeleteStocktake("st1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
