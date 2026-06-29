package gerrit

import (
	"context"
	"net/url"
)

// ListRights lists the access rights for one or more projects, keyed by project
// name (GET /access/?project=...). Requires permission to read the projects'
// access configuration.
func (s *AccessService) ListRights(ctx context.Context, projects ...string) (map[string]ProjectAccessInfo, error) {
	q := url.Values{}
	for _, p := range projects {
		if p != "" {
			q.Add("project", p)
		}
	}
	var out map[string]ProjectAccessInfo
	if err := s.client.get(ctx, "access/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}
