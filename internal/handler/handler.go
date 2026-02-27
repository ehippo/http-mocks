package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/yourorg/httpmock/internal/model"
	"github.com/yourorg/httpmock/internal/store"
)

// ---- helpers ----------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readBody(r *http.Request) string {
	b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1 MB cap
	return string(b)
}

// ---- Management API handlers ------------------------------------------------

type MocksHandler struct {
	store store.Store
}

func NewMocksHandler(s store.Store) *MocksHandler {
	return &MocksHandler{store: s}
}

// GET /api/mocks
func (h *MocksHandler) List(w http.ResponseWriter, r *http.Request) {
	mocks, err := h.store.ListMocks()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, mocks)
}

// GET /api/mocks/{id}
func (h *MocksHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	m, err := h.store.GetMock(id)
	if err == store.ErrNotFound {
		writeError(w, http.StatusNotFound, "mock not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// POST /api/mocks
func (h *MocksHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateMockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if err := validateMockRequest(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	m, err := h.store.CreateMock(&req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

// PUT /api/mocks/{id}
func (h *MocksHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req model.UpdateMockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if err := validateMockRequest(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	m, err := h.store.UpdateMock(id, &req)
	if err == store.ErrNotFound {
		writeError(w, http.StatusNotFound, "mock not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// DELETE /api/mocks/{id}
func (h *MocksHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.store.DeleteMock(id); err == store.ErrNotFound {
		writeError(w, http.StatusNotFound, "mock not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/hits?limit=N
func (h *MocksHandler) ListHits(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	hits, err := h.store.ListHits(limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, hits)
}

// DELETE /api/hits
func (h *MocksHandler) ClearHits(w http.ResponseWriter, r *http.Request) {
	if err := h.store.ClearHits(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /health
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---- Mock server (catch-all) ------------------------------------------------

type MockServer struct {
	store  store.Store
	logger *slog.Logger
}

func NewMockServer(s store.Store, logger *slog.Logger) *MockServer {
	return &MockServer{store: s, logger: logger}
}

// ServeHTTP matches the incoming request against all enabled mocks and
// replies with the first match (highest priority). Unmatched requests get 404.
func (ms *MockServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body := readBody(r)

	mocks, err := ms.store.ListMocks()
	if err != nil {
		ms.logger.Error("failed to list mocks", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	reqHeaders := map[string]string{}
	for k, vals := range r.Header {
		reqHeaders[k] = strings.Join(vals, ", ")
	}

	var matched *model.Mock
	for _, m := range mocks {
		if matchMock(m, r) && matchBody(m, body) {
			matched = m
			break
		}
	}

	hit := &model.MockHit{
		ID:         uuid.NewString(),
		Timestamp:  time.Now().UTC(),
		Method:     r.Method,
		Path:       r.URL.Path,
		ReqHeaders: reqHeaders,
		ReqBody:    body,
		Matched:    matched != nil,
	}

	if matched == nil {
		hit.StatusCode = http.StatusNotFound
		_ = ms.store.RecordHit(hit)
		ms.logger.Info("no mock matched",
			"method", r.Method, "path", r.URL.Path)
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "no mock matched this request",
			"path":  r.URL.Path,
			"method": r.Method,
		})
		return
	}

	hit.MockID = matched.ID
	hit.StatusCode = matched.StatusCode
	_ = ms.store.RecordHit(hit)
	_ = ms.store.IncrementHitCount(matched.ID)

	ms.logger.Info("mock matched",
		"mock_id", matched.ID,
		"mock_name", matched.Name,
		"method", r.Method,
		"path", r.URL.Path,
	)

	// Artificial delay
	if matched.DelayMs > 0 {
		time.Sleep(time.Duration(matched.DelayMs) * time.Millisecond)
	}

	// Set response headers
	for k, v := range matched.RespHeaders {
		w.Header().Set(k, v)
	}
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}

	w.WriteHeader(matched.StatusCode)
	_, _ = w.Write([]byte(matched.RespBody))
}

// ---- Validation -------------------------------------------------------------

func validateMockRequest(req *model.CreateMockRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if strings.TrimSpace(req.Method) == "" {
		return fmt.Errorf("method is required")
	}
	if strings.TrimSpace(req.Path) == "" {
		return fmt.Errorf("path is required")
	}
	if req.StatusCode < 100 || req.StatusCode > 599 {
		return fmt.Errorf("status_code must be between 100 and 599")
	}
	return nil
}
