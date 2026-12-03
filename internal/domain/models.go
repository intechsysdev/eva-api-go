package domain

// SyncRequest represents the input payload to trigger a sync between APIs.
type SyncRequest struct {
	ResourceID string `json:"resource_id"`
}

// SourceResource represents the data structure returned by the Source API.
type SourceResource struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Payload any    `json:"payload,omitempty"`
}

// TargetResource represents the data structure expected by the Target API.
type TargetResource struct {
	ExternalID string `json:"external_id"`
	Title      string `json:"title"`
	Data       any    `json:"data,omitempty"`
}

// SyncResult represents the outcome of an API-to-API synchronization operation.
type SyncResult struct {
	ResourceID string `json:"resource_id"`
	Status     string `json:"status"`
}
