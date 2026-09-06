package domain

import (
	"encoding/json"
	"time"
)

type ProcessRun struct {
	ID               string          `json:"id"`
	ProcessID        string          `json:"processId"`
	WorkspaceID      string          `json:"workspaceId"`
	ProcessName      string          `json:"processName"`
	ProcessVersion   int             `json:"processVersion"`
	Status           string          `json:"status"`
	CurrentNodeID    string          `json:"currentNodeId"`
	CurrentNodeLabel string          `json:"currentNodeLabel"`
	CurrentNodeType  string          `json:"currentNodeType"`
	CurrentAssignee  string          `json:"currentAssignee"`
	Nodes            json.RawMessage `json:"nodes,omitempty"`
	Edges            json.RawMessage `json:"edges,omitempty"`
	DueAt            *time.Time      `json:"dueAt"`
	StartedBy        string          `json:"startedBy"`
	StartedByName    string          `json:"startedByName"`
	StartedAt        time.Time       `json:"startedAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
	CompletedAt      *time.Time      `json:"completedAt"`
	Events           []RunEvent      `json:"events,omitempty"`
}

type RunEvent struct {
	ID        string    `json:"id"`
	RunID     string    `json:"runId"`
	EventType string    `json:"eventType"`
	NodeID    *string   `json:"nodeId"`
	NodeLabel string    `json:"nodeLabel"`
	Branch    *string   `json:"branch"`
	Note      string    `json:"note"`
	ActorID   string    `json:"actorId"`
	ActorName string    `json:"actorName"`
	CreatedAt time.Time `json:"createdAt"`
}
