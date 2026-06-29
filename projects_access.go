package gerrit

import (
	"context"
	"net/url"
)

// GetAccess returns the effective access rights (local and inherited) for a
// project.
func (s *ProjectsService) GetAccess(ctx context.Context, id string) (*ProjectAccessInfo, error) {
	var out ProjectAccessInfo
	if err := s.client.get(ctx, "projects/"+encodeID(id)+"/access", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetAccess applies access-rule additions/removals to a project and returns the
// resulting access info.
func (s *ProjectsService) SetAccess(ctx context.Context, id string, input SetAccessInput) (*ProjectAccessInfo, error) {
	var out ProjectAccessInfo
	if err := s.client.post(ctx, "projects/"+encodeID(id)+"/access", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateAccessChange proposes access changes as a review change rather than
// applying them directly (PUT .../access:review). Returns the created change.
func (s *ProjectsService) CreateAccessChange(ctx context.Context, id string, input SetAccessInput) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.put(ctx, "projects/"+encodeID(id)+"/access:review", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CheckAccess runs Gerrit's access check for an account against a
// project/ref/permission tuple. Requires the "View Access" global capability.
// account is a numeric id or email; ref and perm may be empty to check
// project-level visibility / read access.
func (s *ProjectsService) CheckAccess(ctx context.Context, projectID, account, ref, perm string) (*AccessCheckInfo, error) {
	q := url.Values{}
	q.Set("account", account)
	if ref != "" {
		q.Set("ref", ref)
	}
	if perm != "" {
		q.Set("perm", perm)
	}
	var out AccessCheckInfo
	if err := s.client.get(ctx, "projects/"+encodeID(projectID)+"/check.access", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
