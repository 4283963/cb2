package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"drone-avoidance-gateway/internal/model"
	"drone-avoidance-gateway/internal/service"
)

type TelemetryHandler struct {
	collisionService *service.CollisionService
	validate         *validator.Validate
}

func NewTelemetryHandler(collisionService *service.CollisionService) *TelemetryHandler {
	return &TelemetryHandler{
		collisionService: collisionService,
		validate:         validator.New(),
	}
}

type TelemetryResponse struct {
	Success bool                     `json:"success"`
	Alerts  []*model.CollisionAlert  `json:"alerts,omitempty"`
	Message string                   `json:"message,omitempty"`
}

func (h *TelemetryHandler) HandleTelemetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.TelemetryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "Validation failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.Timestamp == 0 {
		req.Timestamp = time.Now().UnixMilli()
	}

	alerts, err := h.collisionService.ProcessTelemetry(&req)
	if err != nil {
		http.Error(w, "Processing failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TelemetryResponse{
		Success: true,
		Alerts:  alerts,
	})
}

func (h *TelemetryHandler) HandleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status := map[string]interface{}{
		"success":       true,
		"drone_count":   h.collisionService.GetDroneCount(),
		"cell_count":    h.collisionService.GetCellCount(),
		"active_alerts": len(h.collisionService.GetActiveAlerts()),
		"timestamp":     time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (h *TelemetryHandler) HandleAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	alerts := h.collisionService.GetActiveAlerts()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"alerts":  alerts,
		"count":   len(alerts),
	})
}
