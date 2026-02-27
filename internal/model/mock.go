package model

import "time"

// Mock represents a configured HTTP mock endpoint.
type Mock struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`

	// Matching criteria
	Method      string            `json:"method"`           // GET, POST, PUT, DELETE, PATCH, * for any
	Path        string            `json:"path"`             // exact path or pattern, e.g. /api/users/{id}
	QueryParams map[string]string `json:"query_params,omitempty"` // optional query param matching
	ReqHeaders  map[string]string `json:"req_headers,omitempty"`  // optional request header matching
	ReqBody     string            `json:"req_body,omitempty"`     // optional request body matching (substring or exact)
	BodyMatch   string            `json:"body_match,omitempty"`   // "exact", "contains", "regex" (default: contains)

	// Response to serve
	StatusCode  int               `json:"status_code"`
	RespHeaders map[string]string `json:"resp_headers,omitempty"`
	RespBody    string            `json:"resp_body,omitempty"`
	DelayMs     int               `json:"delay_ms,omitempty"` // artificial delay in milliseconds

	// Metadata
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	HitCount    int64             `json:"hit_count"`
	Enabled     bool              `json:"enabled"`
	Priority    int               `json:"priority"` // higher = evaluated first
}

// CreateMockRequest is the payload for creating a new mock.
type CreateMockRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	ReqHeaders  map[string]string `json:"req_headers,omitempty"`
	ReqBody     string            `json:"req_body,omitempty"`
	BodyMatch   string            `json:"body_match,omitempty"`
	StatusCode  int               `json:"status_code"`
	RespHeaders map[string]string `json:"resp_headers,omitempty"`
	RespBody    string            `json:"resp_body,omitempty"`
	DelayMs     int               `json:"delay_ms,omitempty"`
	Enabled     *bool             `json:"enabled,omitempty"`
	Priority    int               `json:"priority,omitempty"`
}

// UpdateMockRequest is the payload for updating an existing mock.
type UpdateMockRequest = CreateMockRequest

// MockHit is a recorded request that matched (or didn't match) a mock.
type MockHit struct {
	ID         string            `json:"id"`
	MockID     string            `json:"mock_id,omitempty"` // empty if no match
	Timestamp  time.Time         `json:"timestamp"`
	Method     string            `json:"method"`
	Path       string            `json:"path"`
	ReqHeaders map[string]string `json:"req_headers"`
	ReqBody    string            `json:"req_body,omitempty"`
	StatusCode int               `json:"status_code"`
	Matched    bool              `json:"matched"`
}
