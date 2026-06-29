package gerrit

import "context"

// TagInfo describes a project tag.
type TagInfo struct {
	Ref       string         `json:"ref"`
	Revision  string         `json:"revision,omitempty"`
	Object    string         `json:"object,omitempty"`
	Message   string         `json:"message,omitempty"`
	Tagger    *GitPersonInfo `json:"tagger,omitempty"`
	Created   string         `json:"created,omitempty"`
	CanDelete bool           `json:"can_delete,omitempty"`
	WebLinks  []WebLinkInfo  `json:"web_links,omitempty"`
}

// TagInput is the body for creating a tag.
type TagInput struct {
	Ref      string `json:"ref,omitempty"`
	Revision string `json:"revision,omitempty"`
	Message  string `json:"message,omitempty"`
}

// DeleteTagsInput is the body for deleting multiple tags at once.
type DeleteTagsInput struct {
	Tags []string `json:"tags"`
}

// ListTags returns the tags of a project.
func (s *ProjectsService) ListTags(ctx context.Context, project string, opts RefListOptions) ([]TagInfo, error) {
	var out []TagInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/tags/", opts.values(), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetTag returns a single tag.
func (s *ProjectsService) GetTag(ctx context.Context, project, tag string) (*TagInfo, error) {
	var out TagInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/tags/"+encodeID(tag), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTag creates a new tag.
func (s *ProjectsService) CreateTag(ctx context.Context, project, tag string, input TagInput) (*TagInfo, error) {
	var out TagInfo
	if err := s.client.put(ctx, "projects/"+encodeID(project)+"/tags/"+encodeID(tag), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteTag deletes a single tag.
func (s *ProjectsService) DeleteTag(ctx context.Context, project, tag string) error {
	return s.client.delete(ctx, "projects/"+encodeID(project)+"/tags/"+encodeID(tag), nil)
}

// DeleteTags deletes multiple tags in one request.
func (s *ProjectsService) DeleteTags(ctx context.Context, project string, tags ...string) error {
	return s.client.post(ctx, "projects/"+encodeID(project)+"/tags:delete", DeleteTagsInput{Tags: tags}, nil)
}
