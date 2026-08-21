package store

import (
	"testing"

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
