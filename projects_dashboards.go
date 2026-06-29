package gerrit

import "context"

// DashboardInfo describes a project dashboard.
type DashboardInfo struct {
	ID              string                 `json:"id,omitempty"`
	Project         string                 `json:"project,omitempty"`
	DefiningProject string                 `json:"defining_project,omitempty"`
	Ref             string                 `json:"ref,omitempty"`
	Path            string                 `json:"path,omitempty"`
	Description     string                 `json:"description,omitempty"`
	Foreach         string                 `json:"foreach,omitempty"`
	URL             string                 `json:"url,omitempty"`
	IsDefault       bool                   `json:"is_default,omitempty"`
	Title           string                 `json:"title,omitempty"`
	Sections        []DashboardSectionInfo `json:"sections,omitempty"`
}

// DashboardSectionInfo is one section of a dashboard.
type DashboardSectionInfo struct {
	Name  string `json:"name,omitempty"`
	Query string `json:"query,omitempty"`
}

// DashboardInput is the body for creating/updating a dashboard.
type DashboardInput struct {
	ID            string `json:"id,omitempty"`
	CommitMessage string `json:"commit_message,omitempty"`
	Title         string `json:"title,omitempty"`
	Description   string `json:"description,omitempty"`
	Foreach       string `json:"foreach,omitempty"`
}

// ListDashboards returns the dashboards defined on a project.
func (s *ProjectsService) ListDashboards(ctx context.Context, project string) ([]DashboardInfo, error) {
	var out []DashboardInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/dashboards/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDashboard returns a single dashboard ("default" returns the default one).
func (s *ProjectsService) GetDashboard(ctx context.Context, project, dashboard string) (*DashboardInfo, error) {
	var out DashboardInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/dashboards/"+encodeID(dashboard), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetDashboard creates or updates a dashboard.
func (s *ProjectsService) SetDashboard(ctx context.Context, project, dashboard string, input DashboardInput) (*DashboardInfo, error) {
	var out DashboardInfo
	if err := s.client.put(ctx, "projects/"+encodeID(project)+"/dashboards/"+encodeID(dashboard), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDashboard deletes a dashboard.
func (s *ProjectsService) DeleteDashboard(ctx context.Context, project, dashboard string) error {
	return s.client.delete(ctx, "projects/"+encodeID(project)+"/dashboards/"+encodeID(dashboard), nil)
}
