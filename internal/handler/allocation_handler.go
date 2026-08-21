package handler

import (
	"net/http"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/httpx"
)

func (s *Server) registerAllocationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/allocations", s.createAllocation)
	mux.HandleFunc("GET /api/allocations", s.listAllocations)
	mux.HandleFunc("GET /api/allocations/{id}", s.getAllocation)
	mux.HandleFunc("POST /api/allocations/{id}/overdue", s.markAllocationOverdue)
	mux.HandleFunc("POST /api/allocations/{id}/return", s.returnAllocation)
}

type allocationRequest struct {
	AssetID        string `json:"asset_id"`
	UserName       string `json:"user_name"`
	Department     string `json:"department"`
	AllocDate      string `json:"alloc_date"`
	ExpectedReturn string `json:"expected_return"`
}

func (s *Server) createAllocation(w http.ResponseWriter, r *http.Request) {
	var req allocationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAllocation(model.Allocation{
		AssetID: req.AssetID, UserName: req.UserName, Department: req.Department,
		AllocDate: req.AllocDate, ExpectedReturn: req.ExpectedReturn,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAllocations(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AllocationFilter{
		AssetID:    r.URL.Query().Get("asset_id"),
		Status:     r.URL.Query().Get("status"),
		UserName:   r.URL.Query().Get("user_name"),
		Department: r.URL.Query().Get("department"),
	}
	items, total, err := s.svc.ListAllocations(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAllocation(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.GetAllocation(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) markAllocationOverdue(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.MarkAllocationOverdue(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

type returnRequest struct {
	ReturnDate string `json:"return_date"`
	Condition  string `json:"condition"`
	Remark     string `json:"remark"`
}

func (s *Server) returnAllocation(w http.ResponseWriter, r *http.Request) {
	var req returnRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, err := s.svc.ReturnAllocation(r.PathValue("id"), req.ReturnDate, req.Condition, req.Remark)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rec)
}
