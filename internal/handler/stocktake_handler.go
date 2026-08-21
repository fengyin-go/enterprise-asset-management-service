package handler

import (
	"net/http"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/httpx"
)

func (s *Server) registerStocktakeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/stocktakes", s.createStocktake)
	mux.HandleFunc("GET /api/stocktakes", s.listStocktakes)
	mux.HandleFunc("GET /api/stocktakes/{id}", s.getStocktake)
	mux.HandleFunc("POST /api/stocktakes/{id}/finish", s.finishStocktake)
	mux.HandleFunc("DELETE /api/stocktakes/{id}", s.deleteStocktake)
}

type stocktakeItemRequest struct {
	AssetID     string `json:"asset_id"`
	ActualCount int    `json:"actual_count"`
	Status      string `json:"status"`
}

type stocktakeRequest struct {
	Name  string                 `json:"name"`
	Date  string                 `json:"date"`
	Items []stocktakeItemRequest `json:"items"`
}

func (s *Server) createStocktake(w http.ResponseWriter, r *http.Request) {
	var req stocktakeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	items := make([]model.StocktakeItem, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, model.StocktakeItem{AssetID: it.AssetID, ActualCount: it.ActualCount, Status: it.Status})
	}
	st, err := s.svc.CreateStocktake(model.Stocktake{Name: req.Name, Date: req.Date, Items: items})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, st)
}

func (s *Server) listStocktakes(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	items, total, err := s.svc.ListStocktakes(pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getStocktake(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.GetStocktake(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

func (s *Server) finishStocktake(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.FinishStocktake(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

func (s *Server) deleteStocktake(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteStocktake(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
