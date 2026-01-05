package main

import (
	"sync"
	"time"
)

type ServiceStatus string

const (
	Operational  ServiceStatus = "operational"
	Degraded     ServiceStatus = "degraded"
	PartialOutage ServiceStatus = "partial_outage"
	MajorOutage  ServiceStatus = "major_outage"
	Maintenance  ServiceStatus = "maintenance"
)

type Service struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Status    ServiceStatus `json:"status"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type IncidentStatus string

const (
	Investigating IncidentStatus = "investigating"
	Identified    IncidentStatus = "identified"
	Monitoring    IncidentStatus = "monitoring"
	Resolved      IncidentStatus = "resolved"
)

type IncidentUpdate struct {
	ID        string         `json:"id"`
	Status    IncidentStatus `json:"status"`
	Message   string         `json:"message"`
	CreatedAt time.Time      `json:"created_at"`
}

type Incident struct {
	ID         string           `json:"id"`
	Title      string           `json:"title"`
	Status     IncidentStatus   `json:"status"`
	Impact     ServiceStatus    `json:"impact"`
	ServiceIDs []string         `json:"service_ids"`
	Updates    []IncidentUpdate `json:"updates"`
	CreatedAt  time.Time        `json:"created_at"`
	ResolvedAt *time.Time       `json:"resolved_at,omitempty"`
}

type StatusPage struct {
	mu        sync.RWMutex
	Services  map[string]*Service
	Incidents map[string]*Incident
}

func NewStatusPage() *StatusPage {
	sp := &StatusPage{
		Services:  make(map[string]*Service),
		Incidents: make(map[string]*Incident),
	}

	// Initialize default services
	defaults := []struct{ id, name string }{
		{"api", "API"},
		{"web", "Web Application"},
		{"database", "Database"},
		{"cdn", "CDN"},
		{"auth", "Authentication"},
	}

	for _, s := range defaults {
		sp.Services[s.id] = &Service{
			ID:        s.id,
			Name:      s.name,
			Status:    Operational,
			UpdatedAt: time.Now(),
		}
	}

	return sp
}

func (sp *StatusPage) GetServices() []*Service {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	services := make([]*Service, 0, len(sp.Services))
	for _, s := range sp.Services {
		services = append(services, s)
	}
	return services
}

func (sp *StatusPage) GetActiveIncidents() []*Incident {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	incidents := make([]*Incident, 0)
	for _, inc := range sp.Incidents {
		if inc.Status != Resolved {
			incidents = append(incidents, inc)
		}
	}
	return incidents
}

func (sp *StatusPage) GetPastIncidents(days int) []*Incident {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	cutoff := time.Now().AddDate(0, 0, -days)
	incidents := make([]*Incident, 0)
	for _, inc := range sp.Incidents {
		if inc.CreatedAt.After(cutoff) && inc.Status == Resolved {
			incidents = append(incidents, inc)
		}
	}
	return incidents
}

func (sp *StatusPage) UpdateService(id string, status ServiceStatus) *Service {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if svc, ok := sp.Services[id]; ok {
		svc.Status = status
		svc.UpdatedAt = time.Now()
		return svc
	}
	return nil
}

func (sp *StatusPage) CreateIncident(title string, impact ServiceStatus, serviceIDs []string, message string) *Incident {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	id := generateID()
	incident := &Incident{
		ID:         id,
		Title:      title,
		Status:     Investigating,
		Impact:     impact,
		ServiceIDs: serviceIDs,
		Updates: []IncidentUpdate{
			{
				ID:        generateID(),
				Status:    Investigating,
				Message:   message,
				CreatedAt: time.Now(),
			},
		},
		CreatedAt: time.Now(),
	}

	sp.Incidents[id] = incident

	// Update affected services
	for _, sid := range serviceIDs {
		if svc, ok := sp.Services[sid]; ok {
			svc.Status = impact
			svc.UpdatedAt = time.Now()
		}
	}

	return incident
}

func (sp *StatusPage) UpdateIncident(id string, status IncidentStatus, message string) *Incident {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	inc, ok := sp.Incidents[id]
	if !ok {
		return nil
	}

	inc.Status = status
	inc.Updates = append(inc.Updates, IncidentUpdate{
		ID:        generateID(),
		Status:    status,
		Message:   message,
		CreatedAt: time.Now(),
	})

	if status == Resolved {
		now := time.Now()
		inc.ResolvedAt = &now

		// Restore affected services
		for _, sid := range inc.ServiceIDs {
			if svc, ok := sp.Services[sid]; ok {
				svc.Status = Operational
				svc.UpdatedAt = time.Now()
			}
		}
	}

	return inc
}

func generateID() string {
	return time.Now().Format("20060102150405.000000")
}

func (sp *StatusPage) OverallStatus() ServiceStatus {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	worst := Operational
	priority := map[ServiceStatus]int{
		Operational:   0,
		Maintenance:   1,
		Degraded:      2,
		PartialOutage: 3,
		MajorOutage:   4,
	}

	for _, svc := range sp.Services {
		if priority[svc.Status] > priority[worst] {
			worst = svc.Status
		}
	}

	return worst
}
