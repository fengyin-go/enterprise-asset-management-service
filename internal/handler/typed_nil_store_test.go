package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"assetmgmt/internal/config"
	"assetmgmt/internal/service"
	"assetmgmt/internal/store"
	"assetmgmt/pkg/logger"
)

func TestTypedNilStoreDoesNotBreakRequestLifecycle(t *testing.T) {
	var memory *store.MemoryStore
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	svc := service.New(memory, log, cfg)
	routes := NewServer(svc, log, cfg).Routes()

	create := httptest.NewRequest(http.MethodPost, "/api/categories", strings.NewReader(`{"name":"办公设备","code":"office"}`))
	create.Header.Set("Content-Type", "application/json")
	createResult := httptest.NewRecorder()
	routes.ServeHTTP(createResult, create)
	if createResult.Code != http.StatusCreated {
		t.Errorf("create status=%d body=%s", createResult.Code, createResult.Body.String())
	}

	list := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	listResult := httptest.NewRecorder()
	routes.ServeHTTP(listResult, list)
	if listResult.Code != http.StatusOK {
		t.Errorf("list status=%d body=%s", listResult.Code, listResult.Body.String())
	}
	if !strings.Contains(listResult.Body.String(), "办公设备") {
		t.Errorf("created category missing from later request: %s", listResult.Body.String())
	}
}
