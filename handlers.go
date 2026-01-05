package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Handlers struct {
	page *StatusPage
	hub  *Hub
}

func NewHandlers(page *StatusPage, hub *Hub) *Handlers {
	return &Handlers{page: page, hub: hub}
}

// SSE endpoint
func (h *Handlers) HandleEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	clientID := fmt.Sprintf("%d", time.Now().UnixNano())
	client := h.hub.Subscribe(clientID)
	defer h.hub.Unsubscribe(clientID)

	// Send initial state
	initial := map[string]interface{}{
		"services":         h.page.GetServices(),
		"active_incidents": h.page.GetActiveIncidents(),
		"past_incidents":   h.page.GetPastIncidents(7),
		"overall_status":   h.page.OverallStatus(),
		"viewers":          h.hub.ClientCount(),
	}
	data, _ := json.Marshal(initial)
	fmt.Fprintf(w, "event: init\ndata: %s\n\n", data)
	flusher.Flush()

	// Broadcast updated viewer count
	h.hub.Broadcast("viewers", map[string]int{"count": h.hub.ClientCount()})

	for {
		select {
		case <-r.Context().Done():
			h.hub.Broadcast("viewers", map[string]int{"count": h.hub.ClientCount() - 1})
			return
		case msg, ok := <-client.Events:
			if !ok {
				return
			}
			w.Write(msg)
			flusher.Flush()
		}
	}
}

// API: Get current status
func (h *Handlers) HandleGetStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := map[string]interface{}{
		"services":         h.page.GetServices(),
		"active_incidents": h.page.GetActiveIncidents(),
		"past_incidents":   h.page.GetPastIncidents(7),
		"overall_status":   h.page.OverallStatus(),
	}

	json.NewEncoder(w).Encode(status)
}

// API: Update service status
func (h *Handlers) HandleUpdateService(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServiceID string        `json:"service_id"`
		Status    ServiceStatus `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	svc := h.page.UpdateService(req.ServiceID, req.Status)
	if svc == nil {
		http.Error(w, "Service not found", http.StatusNotFound)
		return
	}

	// Broadcast update
	h.hub.Broadcast("service_update", svc)
	h.hub.Broadcast("overall_status", map[string]ServiceStatus{"status": h.page.OverallStatus()})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(svc)
}

// API: Create incident
func (h *Handlers) HandleCreateIncident(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title      string        `json:"title"`
		Impact     ServiceStatus `json:"impact"`
		ServiceIDs []string      `json:"service_ids"`
		Message    string        `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	incident := h.page.CreateIncident(req.Title, req.Impact, req.ServiceIDs, req.Message)

	// Broadcast updates
	h.hub.Broadcast("incident_created", incident)
	h.hub.Broadcast("services", h.page.GetServices())
	h.hub.Broadcast("overall_status", map[string]ServiceStatus{"status": h.page.OverallStatus()})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incident)
}

// API: Update incident
func (h *Handlers) HandleUpdateIncident(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IncidentID string         `json:"incident_id"`
		Status     IncidentStatus `json:"status"`
		Message    string         `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	incident := h.page.UpdateIncident(req.IncidentID, req.Status, req.Message)
	if incident == nil {
		http.Error(w, "Incident not found", http.StatusNotFound)
		return
	}

	// Broadcast updates
	h.hub.Broadcast("incident_updated", incident)
	if req.Status == Resolved {
		h.hub.Broadcast("services", h.page.GetServices())
	}
	h.hub.Broadcast("overall_status", map[string]ServiceStatus{"status": h.page.OverallStatus()})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incident)
}
