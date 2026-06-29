package gerrit

import "context"

// LabelDefinitionInfo describes a review label configured on a project.
type LabelDefinitionInfo struct {
	Name              string            `json:"name,omitempty"`
	ProjectName       string            `json:"project_name,omitempty"`
	Function          string            `json:"function,omitempty"`
	Values            map[string]string `json:"values,omitempty"`
	DefaultValue      int               `json:"default_value,omitempty"`
	Branches          []string          `json:"branches,omitempty"`
	CanOverride       bool              `json:"can_override,omitempty"`
	CopyCondition     string            `json:"copy_condition,omitempty"`
	AllowPostSubmit   bool              `json:"allow_post_submit,omitempty"`
	IgnoreSelfApprove bool              `json:"ignore_self_approval,omitempty"`
}

// LabelDefinitionInput creates or updates a label.
type LabelDefinitionInput struct {
	Name               string            `json:"name,omitempty"`
	Function           string            `json:"function,omitempty"`
	Values             map[string]string `json:"values,omitempty"`
	DefaultValue       *int              `json:"default_value,omitempty"`
	Branches           []string          `json:"branches,omitempty"`
	CanOverride        *bool             `json:"can_override,omitempty"`
	CopyCondition      string            `json:"copy_condition,omitempty"`
	AllowPostSubmit    *bool             `json:"allow_post_submit,omitempty"`
	IgnoreSelfApproval *bool             `json:"ignore_self_approval,omitempty"`
	CommitMessage      string            `json:"commit_message,omitempty"`
}

// BatchLabelInput applies multiple label create/update/delete operations.
type BatchLabelInput struct {
	CommitMessage string                          `json:"commit_message,omitempty"`
	Create        []LabelDefinitionInput          `json:"create,omitempty"`
	Update        map[string]LabelDefinitionInput `json:"update,omitempty"`
	Delete        []string                        `json:"delete,omitempty"`
}

// ListLabels returns the labels defined on a project.
func (s *ProjectsService) ListLabels(ctx context.Context, project string) ([]LabelDefinitionInfo, error) {
	var out []LabelDefinitionInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/labels/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetLabel returns a single label definition.
func (s *ProjectsService) GetLabel(ctx context.Context, project, label string) (*LabelDefinitionInfo, error) {
	var out LabelDefinitionInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/labels/"+encodeID(label), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateLabel creates a new label.
func (s *ProjectsService) CreateLabel(ctx context.Context, project, label string, input LabelDefinitionInput) (*LabelDefinitionInfo, error) {
	var out LabelDefinitionInfo
	if err := s.client.put(ctx, "projects/"+encodeID(project)+"/labels/"+encodeID(label), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetLabel updates an existing label.
func (s *ProjectsService) SetLabel(ctx context.Context, project, label string, input LabelDefinitionInput) (*LabelDefinitionInfo, error) {
	var out LabelDefinitionInfo
	if err := s.client.put(ctx, "projects/"+encodeID(project)+"/labels/"+encodeID(label), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteLabel deletes a label.
func (s *ProjectsService) DeleteLabel(ctx context.Context, project, label string) error {
	return s.client.delete(ctx, "projects/"+encodeID(project)+"/labels/"+encodeID(label), nil)
}

// SetLabels applies a batch of label operations in a single commit.
func (s *ProjectsService) SetLabels(ctx context.Context, project string, input BatchLabelInput) error {
	return s.client.post(ctx, "projects/"+encodeID(project)+"/labels/", input, nil)
}
