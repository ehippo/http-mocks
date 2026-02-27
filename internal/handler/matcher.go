package handler

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/yourorg/httpmock/internal/model"
)

// matchMock returns true if the incoming request matches the mock's criteria.
func matchMock(mock *model.Mock, r *http.Request) bool {
	if !mock.Enabled {
		return false
	}

	// Method: "*" matches anything
	if mock.Method != "*" && !strings.EqualFold(mock.Method, r.Method) {
		return false
	}

	// Path: supports {param} wildcards converted to regex
	if !matchPath(mock.Path, r.URL.Path) {
		return false
	}

	// Query params: all specified params must be present and match
	q := r.URL.Query()
	for k, v := range mock.QueryParams {
		if q.Get(k) != v {
			return false
		}
	}

	// Request headers: all specified headers must be present and match (case-insensitive value)
	for k, v := range mock.ReqHeaders {
		if !strings.EqualFold(r.Header.Get(k), v) {
			return false
		}
	}

	return true
}

// matchPath supports:
//   - Exact match: /api/users
//   - Path params: /api/users/{id}  → matches /api/users/123
//   - Wildcard: /api/**             → matches everything under /api/
func matchPath(pattern, path string) bool {
	// Exact
	if pattern == path {
		return true
	}

	// Convert pattern to regex
	reStr := pathPatternToRegex(pattern)
	re, err := regexp.Compile(reStr)
	if err != nil {
		return false
	}
	return re.MatchString(path)
}

func pathPatternToRegex(pattern string) string {
	// Escape special regex chars except our own wildcards
	escaped := regexp.QuoteMeta(pattern)
	// {param} → [^/]+
	escaped = regexp.MustCompile(`\\\{[^}]+\\\}`).ReplaceAllString(escaped, `[^/]+`)
	// \*\* → .*
	escaped = strings.ReplaceAll(escaped, `\*\*`, `.*`)
	// \* → [^/]+
	escaped = strings.ReplaceAll(escaped, `\*`, `[^/]+`)
	return `^` + escaped + `$`
}

// matchBody checks whether the request body satisfies the mock's body constraint.
func matchBody(mock *model.Mock, body string) bool {
	if mock.ReqBody == "" {
		return true
	}
	switch mock.BodyMatch {
	case "exact":
		return body == mock.ReqBody
	case "regex":
		re, err := regexp.Compile(mock.ReqBody)
		if err != nil {
			return false
		}
		return re.MatchString(body)
	default: // "contains" or empty
		return strings.Contains(body, mock.ReqBody)
	}
}
