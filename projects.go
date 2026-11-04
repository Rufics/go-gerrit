package gerrit

import (
	"context"
	"errors"
	"net/url"
	"strconv"
)

// ProjectListOptions filters and pages the project list endpoint.
type ProjectListOptions struct {
	Prefix      string   // p=  : projects whose name starts with this
	Substring   string   // m=  : projects whose name contains this
	Regex       string   // r=  : projects whose name matches this regex
	Type        string   // type= : ALL, CODE or PERMISSIONS
	Description bool     // d=  : include the description field
	Branches    []string // b=  : include the listed branches' revisions
	Tree        bool     // t=  : include child projects as a tree
	All         bool     // all= : include hidden projects
	State       string   // state= : ACTIVE, READ_ONLY or HIDDEN
	Limit       int      // n=
	Start       int      // S=
}

func (o ProjectListOptions) values() url.Values {
	q := url.Values{}
	if o.Prefix != "" {
		q.Set("p", o.Prefix)
	}
	if o.Substring != "" {
		q.Set("m", o.Substring)
	}
	if o.Regex != "" {
		q.Set("r", o.Regex)
	}
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	boolFlag(q, "d", o.Description)
	for _, b := range o.Branches {
		if b != "" {
			q.Add("b", b)
		}
	}
	boolFlag(q, "t", o.Tree)
	boolFlag(q, "all", o.All)
	if o.State != "" {
		q.Set("state", o.State)
	}
	if o.Limit > 0 {
		q.Set("n", strconv.Itoa(o.Limit))
	}
	if o.Start > 0 {
		q.Set("S", strconv.Itoa(o.Start))
	}
	return q
}

// List returns the projects visible to the caller, keyed by project name.
func (s *ProjectsService) List(ctx context.Context, opts ProjectListOptions) (map[string]ProjectInfo, error) {
	var out map[string]ProjectInfo
	if err := s.client.get(ctx, "projects/", opts.values(), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAll returns every visible project, following pagination. Projects are
// returned as a name-keyed map without a _more marker, so a short page (fewer
// than the page size) signals the end of the list.
func (s *ProjectsService) ListAll(ctx context.Context, opts ProjectListOptions) (map[string]ProjectInfo, error) {
	pageSize := opts.Limit
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	all := make(map[string]ProjectInfo)
	start := opts.Start
	for {
		page := opts
		page.Limit = pageSize
		page.Start = start
		got, err := s.List(ctx, page)
		if err != nil {
			return nil, err
		}
		for k, v := range got {
			all[k] = v
		}
		if len(got) < pageSize {
			return all, nil
		}
		start += len(got)
	}
}

// Get returns a single project by id (name).
func (s *ProjectsService) Get(ctx context.Context, id string) (*ProjectInfo, error) {
	var out ProjectInfo
	if err := s.client.get(ctx, "projects/"+encodeID(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a new project. It is idempotent: if the project already
// exists the existing descriptor is returned without error. Concurrent
// creators are tolerated: when a competing creator wins the race between the
// existence check and the PUT (HTTP 409), the now-existing project is returned.
func (s *ProjectsService) Create(ctx context.Context, id string, input CreateProjectInput) (*ProjectInfo, error) {
	if existing, err := s.Get(ctx, id); err == nil {
		return existing, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	var out ProjectInfo
	err := s.client.put(ctx, "projects/"+encodeID(id), input, &out)
	if errors.Is(err, ErrConflict) {
		return s.Get(ctx, id)
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a project (requires the delete-project plugin). It is
// idempotent: a missing project is treated as success.
func (s *ProjectsService) Delete(ctx context.Context, id string) error {
	err := s.client.delete(ctx, "projects/"+encodeID(id), nil)
	if err == nil || errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// GetDescription returns the project description.
func (s *ProjectsService) GetDescription(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "projects/"+encodeID(id)+"/description", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetDescription sets the project description and returns the new value.
func (s *ProjectsService) SetDescription(ctx context.Context, id, description, commitMessage string) (string, error) {
	body := map[string]string{"description": description}
	if commitMessage != "" {
		body["commit_message"] = commitMessage
	}
	var out string
	if err := s.client.put(ctx, "projects/"+encodeID(id)+"/description", body, &out); err != nil {
		return "", err
	}
	return out, nil
}

// GetParent returns the name of the project's parent.
func (s *ProjectsService) GetParent(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "projects/"+encodeID(id)+"/parent", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetParent reparents the project and returns the new parent name.
func (s *ProjectsService) SetParent(ctx context.Context, id, parent, commitMessage string) (string, error) {
	body := map[string]string{"parent": parent}
	if commitMessage != "" {
		body["commit_message"] = commitMessage
	}
	var out string
	if err := s.client.put(ctx, "projects/"+encodeID(id)+"/parent", body, &out); err != nil {
		return "", err
	}
	return out, nil
}

// GetHEAD returns the project's HEAD ref.
func (s *ProjectsService) GetHEAD(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "projects/"+encodeID(id)+"/HEAD", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetHEAD sets the project's HEAD ref (e.g. "refs/heads/main").
func (s *ProjectsService) SetHEAD(ctx context.Context, id, ref string) (string, error) {
	var out string
	if err := s.client.put(ctx, "projects/"+encodeID(id)+"/HEAD", map[string]string{"ref": ref}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// Index schedules (re)indexing of the project and, optionally, its open changes.
func (s *ProjectsService) Index(ctx context.Context, id string, indexChildren bool) error {
	body := map[string]bool{}
	if indexChildren {
		body["index_children"] = true
	}
	return s.client.post(ctx, "projects/"+encodeID(id)+"/index", body, nil)
}
