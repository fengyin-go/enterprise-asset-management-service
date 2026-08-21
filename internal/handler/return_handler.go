package handler

import (
	"net/http"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/httpx"
)

func (s *Server) registerReturnRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/returns", s.listReturns)
	mux.HandleFunc("GET /api/returns/{id}", s.getReturn)
}

func (s *Server) listReturns(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ReturnFilter{
		AllocationID: r.URL.Query().Get("allocation_id"),
		AssetID:      r.URL.Query().Get("asset_id"),
		Condition:    r.URL.Query().Get("condition"),
	}
	items, total, err := s.svc.ListReturnRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getReturn(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.GetReturnRecord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}
