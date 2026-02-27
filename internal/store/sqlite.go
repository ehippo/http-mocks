package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"github.com/yourorg/httpmock/internal/model"
)

// Store defines the persistence interface.
type Store interface {
	// Mock CRUD
	ListMocks() ([]*model.Mock, error)
	GetMock(id string) (*model.Mock, error)
	CreateMock(req *model.CreateMockRequest) (*model.Mock, error)
	UpdateMock(id string, req *model.UpdateMockRequest) (*model.Mock, error)
	DeleteMock(id string) error
	IncrementHitCount(id string) error

	// Hit log
	RecordHit(hit *model.MockHit) error
	ListHits(limit int) ([]*model.MockHit, error)
	ClearHits() error
}

// SQLiteStore persists mocks in an SQLite database.
type SQLiteStore struct {
	db  *sql.DB
	mu  sync.RWMutex
}

// NewSQLiteStore opens (or creates) an SQLite database at the given path.
func NewSQLiteStore(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", path+"?_journal=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *SQLiteStore) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS mocks (
			id           TEXT PRIMARY KEY,
			name         TEXT NOT NULL,
			description  TEXT,
			method       TEXT NOT NULL,
			path         TEXT NOT NULL,
			query_params TEXT,
			req_headers  TEXT,
			req_body     TEXT,
			body_match   TEXT,
			status_code  INTEGER NOT NULL,
			resp_headers TEXT,
			resp_body    TEXT,
			delay_ms     INTEGER DEFAULT 0,
			created_at   DATETIME NOT NULL,
			updated_at   DATETIME NOT NULL,
			hit_count    INTEGER DEFAULT 0,
			enabled      INTEGER DEFAULT 1,
			priority     INTEGER DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS hits (
			id          TEXT PRIMARY KEY,
			mock_id     TEXT,
			timestamp   DATETIME NOT NULL,
			method      TEXT NOT NULL,
			path        TEXT NOT NULL,
			req_headers TEXT,
			req_body    TEXT,
			status_code INTEGER,
			matched     INTEGER
		);
	`)
	return err
}

// ---- helpers ----------------------------------------------------------------

func toJSON(v interface{}) string {
	if v == nil {
		return "{}"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func fromJSONMap(s string) map[string]string {
	m := map[string]string{}
	if s == "" || s == "{}" {
		return m
	}
	_ = json.Unmarshal([]byte(s), &m)
	return m
}

func scanMock(rows *sql.Rows) (*model.Mock, error) {
	m := &model.Mock{}
	var qp, rh, rqh, rb string
	err := rows.Scan(
		&m.ID, &m.Name, &m.Description, &m.Method, &m.Path,
		&qp, &rh, &m.ReqBody, &m.BodyMatch,
		&m.StatusCode, &rqh, &rb,
		&m.DelayMs, &m.CreatedAt, &m.UpdatedAt, &m.HitCount, &m.Enabled, &m.Priority,
	)
	if err != nil {
		return nil, err
	}
	m.QueryParams = fromJSONMap(qp)
	m.ReqHeaders = fromJSONMap(rh)
	m.RespHeaders = fromJSONMap(rqh)
	m.RespBody = rb
	return m, nil
}

// ---- Store interface --------------------------------------------------------

func (s *SQLiteStore) ListMocks() ([]*model.Mock, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`
		SELECT id, name, description, method, path,
		       query_params, req_headers, req_body, body_match,
		       status_code, resp_headers, resp_body,
		       delay_ms, created_at, updated_at, hit_count, enabled, priority
		FROM mocks ORDER BY priority DESC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mocks []*model.Mock
	for rows.Next() {
		m, err := scanMock(rows)
		if err != nil {
			return nil, err
		}
		mocks = append(mocks, m)
	}
	return mocks, rows.Err()
}

func (s *SQLiteStore) GetMock(id string) (*model.Mock, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`
		SELECT id, name, description, method, path,
		       query_params, req_headers, req_body, body_match,
		       status_code, resp_headers, resp_body,
		       delay_ms, created_at, updated_at, hit_count, enabled, priority
		FROM mocks WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, ErrNotFound
	}
	return scanMock(rows)
}

func (s *SQLiteStore) CreateMock(req *model.CreateMockRequest) (*model.Mock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	m := &model.Mock{
		ID:          uuid.NewString(),
		Name:        req.Name,
		Description: req.Description,
		Method:      req.Method,
		Path:        req.Path,
		QueryParams: req.QueryParams,
		ReqHeaders:  req.ReqHeaders,
		ReqBody:     req.ReqBody,
		BodyMatch:   req.BodyMatch,
		StatusCode:  req.StatusCode,
		RespHeaders: req.RespHeaders,
		RespBody:    req.RespBody,
		DelayMs:     req.DelayMs,
		CreatedAt:   now,
		UpdatedAt:   now,
		Enabled:     enabled,
		Priority:    req.Priority,
	}

	_, err := s.db.Exec(`
		INSERT INTO mocks (id, name, description, method, path,
		                   query_params, req_headers, req_body, body_match,
		                   status_code, resp_headers, resp_body,
		                   delay_ms, created_at, updated_at, hit_count, enabled, priority)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,0,?,?)`,
		m.ID, m.Name, m.Description, m.Method, m.Path,
		toJSON(m.QueryParams), toJSON(m.ReqHeaders), m.ReqBody, m.BodyMatch,
		m.StatusCode, toJSON(m.RespHeaders), m.RespBody,
		m.DelayMs, m.CreatedAt, m.UpdatedAt, m.Enabled, m.Priority,
	)
	return m, err
}

func (s *SQLiteStore) UpdateMock(id string, req *model.UpdateMockRequest) (*model.Mock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	now := time.Now().UTC()
	res, err := s.db.Exec(`
		UPDATE mocks SET
			name=?, description=?, method=?, path=?,
			query_params=?, req_headers=?, req_body=?, body_match=?,
			status_code=?, resp_headers=?, resp_body=?,
			delay_ms=?, updated_at=?, enabled=?, priority=?
		WHERE id=?`,
		req.Name, req.Description, req.Method, req.Path,
		toJSON(req.QueryParams), toJSON(req.ReqHeaders), req.ReqBody, req.BodyMatch,
		req.StatusCode, toJSON(req.RespHeaders), req.RespBody,
		req.DelayMs, now, enabled, req.Priority,
		id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}

	rows, err := s.db.Query(`
		SELECT id, name, description, method, path,
		       query_params, req_headers, req_body, body_match,
		       status_code, resp_headers, resp_body,
		       delay_ms, created_at, updated_at, hit_count, enabled, priority
		FROM mocks WHERE id=?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rows.Next()
	return scanMock(rows)
}

func (s *SQLiteStore) DeleteMock(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	res, err := s.db.Exec(`DELETE FROM mocks WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) IncrementHitCount(id string) error {
	_, err := s.db.Exec(`UPDATE mocks SET hit_count = hit_count + 1 WHERE id=?`, id)
	return err
}

func (s *SQLiteStore) RecordHit(hit *model.MockHit) error {
	_, err := s.db.Exec(`
		INSERT INTO hits (id, mock_id, timestamp, method, path, req_headers, req_body, status_code, matched)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		hit.ID, hit.MockID, hit.Timestamp, hit.Method, hit.Path,
		toJSON(hit.ReqHeaders), hit.ReqBody, hit.StatusCode, hit.Matched,
	)
	return err
}

func (s *SQLiteStore) ListHits(limit int) ([]*model.MockHit, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`
		SELECT id, mock_id, timestamp, method, path, req_headers, req_body, status_code, matched
		FROM hits ORDER BY timestamp DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hits []*model.MockHit
	for rows.Next() {
		h := &model.MockHit{}
		var rh string
		if err := rows.Scan(&h.ID, &h.MockID, &h.Timestamp, &h.Method, &h.Path,
			&rh, &h.ReqBody, &h.StatusCode, &h.Matched); err != nil {
			return nil, err
		}
		h.ReqHeaders = fromJSONMap(rh)
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

func (s *SQLiteStore) ClearHits() error {
	_, err := s.db.Exec(`DELETE FROM hits`)
	return err
}

// ErrNotFound is returned when a record doesn't exist.
var ErrNotFound = fmt.Errorf("not found")
