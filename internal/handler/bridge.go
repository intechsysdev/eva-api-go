package handler

import (
	"encoding/json"
	"net/http"

	"github.com/intechsysdev/eva-api-go/internal/domain"
	"github.com/intechsysdev/eva-api-go/internal/service"
)

// BridgeHandler handles HTTP requests that trigger API-to-API synchronization.
type BridgeHandler struct {
	syncService *service.SyncService
}

// NewBridgeHandler creates a new BridgeHandler.
func NewBridgeHandler(syncService *service.SyncService) *BridgeHandler {
	return &BridgeHandler{syncService: syncService}
}

// Sync handles POST /api/v1/sync requests to transfer data from Source API to Target API.
func (h *BridgeHandler) Sync(w http.ResponseWriter, r *http.Request) {
	var req domain.SyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}

	res, err := h.syncService.SyncResource(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, res)
}
