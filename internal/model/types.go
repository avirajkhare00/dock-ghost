package model

import "time"

// Container represents a Docker container
type Container struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Image     string    `json:"image"`
	CreatedAt time.Time `json:"created_at"`
}

// Run represents a single execution of a container
type Run struct {
	ID            string    `json:"id"`
	ContainerID   string    `json:"container_id"`
	ContainerName string    `json:"container_name"`
	ExitCode      int       `json:"exit_code"`
	StartedAt     time.Time `json:"started_at"`
	EndedAt       time.Time `json:"ended_at"`
	ExitError     string    `json:"exit_error,omitempty"` // e.g., "OOMKilled"
	Config        string    `json:"config"`               // JSON snapshot of config
}

// Event represents a significant lifecycle event
type Event struct {
	ID          string    `json:"id"`
	ContainerID string    `json:"container_id"`
	Type        string    `json:"type"` // start, stop, die, oom
	Timestamp   time.Time `json:"timestamp"`
	Details     string    `json:"details,omitempty"`
}
