package gerrit

import (
	"context"
	"net/url"
)

// DocResult is a single documentation search hit.
type DocResult struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Search runs a full-text search over the server documentation. It does not
// require authentication.
func (s *DocumentationService) Search(ctx context.Context, query string) ([]DocResult, error) {
	q := url.Values{}
	q.Set("q", query)
	var out []DocResult
	if err := s.client.get(ctx, "Documentation/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}
