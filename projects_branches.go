package gerrit

import (
	"context"
	"net/url"
	"strconv"
)

// BranchInfo describes a project branch.
type BranchInfo struct {
	Ref       string        `json:"ref"`
	Revision  string        `json:"revision,omitempty"`
	CanDelete bool          `json:"can_delete,omitempty"`
	WebLinks  []WebLinkInfo `json:"web_links,omitempty"`
}

// BranchInput is the body for creating a branch.
type BranchInput struct {
	Ref      string `json:"ref,omitempty"`
	Revision string `json:"revision,omitempty"`
}

// DeleteBranchesInput is the body for deleting multiple branches at once.
type DeleteBranchesInput struct {
	Branches []string `json:"branches"`
}

// RefListOptions filters and pages the branch/tag list endpoints.
type RefListOptions struct {
	Limit     int    // n=
	Skip      int    // s=
	Substring string // m=
	Regex     string // r=
}

func (o RefListOptions) values() url.Values {
	q := url.Values{}
	if o.Limit > 0 {
		q.Set("n", strconv.Itoa(o.Limit))
	}
	if o.Skip > 0 {
		q.Set("s", strconv.Itoa(o.Skip))
	}
	if o.Substring != "" {
		q.Set("m", o.Substring)
	}
	if o.Regex != "" {
		q.Set("r", o.Regex)
	}
	return q
}

// ListBranches returns the branches of a project.
func (s *ProjectsService) ListBranches(ctx context.Context, project string, opts RefListOptions) ([]BranchInfo, error) {
	var out []BranchInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/branches/", opts.values(), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetBranch returns a single branch (e.g. "main" or "refs/heads/main").
func (s *ProjectsService) GetBranch(ctx context.Context, project, branch string) (*BranchInfo, error) {
	var out BranchInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/branches/"+encodeID(branch), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateBranch creates a new branch.
func (s *ProjectsService) CreateBranch(ctx context.Context, project, branch string, input BranchInput) (*BranchInfo, error) {
	var out BranchInfo
	if err := s.client.put(ctx, "projects/"+encodeID(project)+"/branches/"+encodeID(branch), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteBranch deletes a single branch.
func (s *ProjectsService) DeleteBranch(ctx context.Context, project, branch string) error {
	return s.client.delete(ctx, "projects/"+encodeID(project)+"/branches/"+encodeID(branch), nil)
}

// DeleteBranches deletes multiple branches in one request.
func (s *ProjectsService) DeleteBranches(ctx context.Context, project string, branches ...string) error {
	return s.client.post(ctx, "projects/"+encodeID(project)+"/branches:delete", DeleteBranchesInput{Branches: branches}, nil)
}

// GetBranchContent returns the (base64-decoded) content of a file on a branch.
func (s *ProjectsService) GetBranchContent(ctx context.Context, project, branch, file string) ([]byte, error) {
	return s.client.getContent(ctx, "projects/"+encodeID(project)+"/branches/"+encodeID(branch)+"/files/"+encodeID(file)+"/content", nil)
}

// GetReflog returns the reflog of a branch (admin only).
func (s *ProjectsService) GetReflog(ctx context.Context, project, branch string) ([]ReflogEntryInfo, error) {
	var out []ReflogEntryInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/branches/"+encodeID(branch)+"/reflog", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
