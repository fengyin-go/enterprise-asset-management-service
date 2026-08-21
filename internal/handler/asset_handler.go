package handler

import (
	"net/http"

	"assetmgmt/internal/model"
	"assetmgmt/pkg/httpx"
)

func (s *Server) registerAssetRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/assets", s.createAsset)
	mux.HandleFunc("GET /api/assets", s.listAssets)
	mux.HandleFunc("GET /api/assets/{id}", s.getAsset)
	mux.HandleFunc("PUT /api/assets/{id}", s.updateAsset)
	mux.HandleFunc("DELETE /api/assets/{id}", s.deleteAsset)
	mux.HandleFunc("POST /api/assets/{id}/repair", s.repairAsset)
	mux.HandleFunc("POST /api/assets/{id}/scrap", s.scrapAsset)
}

type assetRequest struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	CategoryID   string `json:"category_id"`
	Price        int64  `json:"price"`
	PurchaseDate string `json:"purchase_date"`
	Location     string `json:"location"`
	Description  string `json:"description"`
	Status       string `json:"status"`
}

func (s *Server) createAsset(w http.ResponseWriter, r *http.Request) {
	var req assetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAsset(model.Asset{
		Name: req.Name, Code: req.Code, CategoryID: req.CategoryID, Price: req.Price,
		PurchaseDate: req.PurchaseDate, Location: req.Location, Description: req.Description, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AssetFilter{
		CategoryID: r.URL.Query().Get("category_id"),
		Status:     r.URL.Query().Get("status"),
		Location:   r.URL.Query().Get("location"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListAssets(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAsset(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.GetAsset(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) updateAsset(w http.ResponseWriter, r *http.Request) {
	var req assetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateAsset(r.PathValue("id"), model.Asset{
		Name: req.Name, Code: req.Code, CategoryID: req.CategoryID, Price: req.Price,
		PurchaseDate: req.PurchaseDate, Location: req.Location, Description: req.Description, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAsset(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteAsset(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) repairAsset(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.RepairAsset(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) scrapAsset(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.ScrapAsset(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}
