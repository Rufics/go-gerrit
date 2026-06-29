package gerrit

import "context"

// SubmitRequirementInfo describes a submit requirement configured on a project.
type SubmitRequirementInfo struct {
	Name                         string `json:"name,omitempty"`
	Description                  string `json:"description,omitempty"`
	ApplicabilityExpression      string `json:"applicability_expression,omitempty"`
	SubmittabilityExpression     string `json:"submittability_expression,omitempty"`
	OverrideExpression           string `json:"override_expression,omitempty"`
	AllowOverrideInChildProjects bool   `json:"allow_override_in_child_projects,omitempty"`
}

// SubmitRequirementInput creates or updates a submit requirement.
type SubmitRequirementInput struct {
	Name                         string `json:"name,omitempty"`
	Description                  string `json:"description,omitempty"`
	ApplicabilityExpression      string `json:"applicability_expression,omitempty"`
	SubmittabilityExpression     string `json:"submittability_expression,omitempty"`
	OverrideExpression           string `json:"override_expression,omitempty"`
	AllowOverrideInChildProjects bool   `json:"allow_override_in_child_projects,omitempty"`
	CommitMessage                string `json:"commit_message,omitempty"`
}

// ListSubmitRequirements returns the submit requirements of a project.
func (s *ProjectsService) ListSubmitRequirements(ctx context.Context, project string) ([]SubmitRequirementInfo, error) {
	var out []SubmitRequirementInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/submit_requirements/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSubmitRequirement returns a single submit requirement.
func (s *ProjectsService) GetSubmitRequirement(ctx context.Context, project, name string) (*SubmitRequirementInfo, error) {
	var out SubmitRequirementInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/submit_requirements/"+encodeID(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateSubmitRequirement creates a new submit requirement.
func (s *ProjectsService) CreateSubmitRequirement(ctx context.Context, project, name string, input SubmitRequirementInput) (*SubmitRequirementInfo, error) {
	var out SubmitRequirementInfo
	if err := s.client.put(ctx, "projects/"+encodeID(project)+"/submit_requirements/"+encodeID(name), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateSubmitRequirement updates an existing submit requirement.
func (s *ProjectsService) UpdateSubmitRequirement(ctx context.Context, project, name string, input SubmitRequirementInput) (*SubmitRequirementInfo, error) {
	var out SubmitRequirementInfo
	if err := s.client.put(ctx, "projects/"+encodeID(project)+"/submit_requirements/"+encodeID(name), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteSubmitRequirement deletes a submit requirement.
func (s *ProjectsService) DeleteSubmitRequirement(ctx context.Context, project, name string) error {
	return s.client.delete(ctx, "projects/"+encodeID(project)+"/submit_requirements/"+encodeID(name), nil)
}
