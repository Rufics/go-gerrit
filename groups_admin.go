package gerrit

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
)

// GroupListOptions filters the group list endpoint.
type GroupListOptions struct {
	Project   string   // p=  : groups owned/visible within a project
	User      string   // u=  : groups a user is a member of
	Owned     bool     // owned : only groups owned by the caller
	Substring string   // m=  : name substring match
	Regex     string   // r=  : name regex match
	Limit     int      // n=
	Start     int      // S=
	Options   []string // o=  : INCLUDES, MEMBERS
}

func (o GroupListOptions) values() url.Values {
	q := url.Values{}
	if o.Project != "" {
		q.Set("p", o.Project)
	}
	if o.User != "" {
		q.Set("u", o.User)
	}
	boolFlag(q, "owned", o.Owned)
	if o.Substring != "" {
		q.Set("m", o.Substring)
	}
	if o.Regex != "" {
		q.Set("r", o.Regex)
	}
	if o.Limit > 0 {
		q.Set("n", strconv.Itoa(o.Limit))
	}
	if o.Start > 0 {
		q.Set("S", strconv.Itoa(o.Start))
	}
	for _, opt := range o.Options {
		if opt != "" {
			q.Add("o", opt)
		}
	}
	return q
}

// GroupOptionsInfo holds a group's options.
type GroupOptionsInfo struct {
	VisibleToAll bool `json:"visible_to_all,omitempty"`
}

// GroupOptionsInput updates a group's options.
type GroupOptionsInput struct {
	VisibleToAll bool `json:"visible_to_all"`
}

// GroupAuditEventInfo is one entry of a group's audit log. Member is either an
// AccountInfo or a GroupInfo depending on Type.
type GroupAuditEventInfo struct {
	Member json.RawMessage `json:"member,omitempty"`
	Type   string          `json:"type,omitempty"`
	User   AccountInfo     `json:"user,omitempty"`
	Date   string          `json:"date,omitempty"`
}

// List returns the groups visible to the caller, keyed by group name.
func (s *GroupsService) List(ctx context.Context, opts GroupListOptions) (map[string]GroupInfo, error) {
	var out map[string]GroupInfo
	if err := s.client.get(ctx, "groups/", opts.values(), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAll returns every visible group, following pagination. A short page (fewer
// than the page size) signals the end of the list.
func (s *GroupsService) ListAll(ctx context.Context, opts GroupListOptions) (map[string]GroupInfo, error) {
	pageSize := opts.Limit
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	all := make(map[string]GroupInfo)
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

// GetName returns a group's name.
func (s *GroupsService) GetName(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "groups/"+url.PathEscape(id)+"/name", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetName renames a group and returns the new name.
func (s *GroupsService) SetName(ctx context.Context, id, name string) (string, error) {
	var out string
	if err := s.client.put(ctx, "groups/"+url.PathEscape(id)+"/name", map[string]string{"name": name}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// GetDescription returns a group's description.
func (s *GroupsService) GetDescription(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "groups/"+url.PathEscape(id)+"/description", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetDescription sets a group's description and returns the new value.
func (s *GroupsService) SetDescription(ctx context.Context, id, description string) (string, error) {
	var out string
	if err := s.client.put(ctx, "groups/"+url.PathEscape(id)+"/description", map[string]string{"description": description}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// DeleteDescription clears a group's description.
func (s *GroupsService) DeleteDescription(ctx context.Context, id string) error {
	return s.client.delete(ctx, "groups/"+url.PathEscape(id)+"/description", nil)
}

// GetOptions returns a group's options.
func (s *GroupsService) GetOptions(ctx context.Context, id string) (*GroupOptionsInfo, error) {
	var out GroupOptionsInfo
	if err := s.client.get(ctx, "groups/"+url.PathEscape(id)+"/options", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetOptions sets a group's options.
func (s *GroupsService) SetOptions(ctx context.Context, id string, input GroupOptionsInput) (*GroupOptionsInfo, error) {
	var out GroupOptionsInfo
	if err := s.client.put(ctx, "groups/"+url.PathEscape(id)+"/options", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetOwner returns the owner group of a group.
func (s *GroupsService) GetOwner(ctx context.Context, id string) (*GroupInfo, error) {
	var out GroupInfo
	if err := s.client.get(ctx, "groups/"+url.PathEscape(id)+"/owner", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetOwner sets the owner group of a group (owner may be a name, UUID or id).
func (s *GroupsService) SetOwner(ctx context.Context, id, owner string) (*GroupInfo, error) {
	var out GroupInfo
	if err := s.client.put(ctx, "groups/"+url.PathEscape(id)+"/owner", map[string]string{"owner": owner}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAuditLog returns the audit log of a group (admin only).
func (s *GroupsService) GetAuditLog(ctx context.Context, id string) ([]GroupAuditEventInfo, error) {
	var out []GroupAuditEventInfo
	if err := s.client.get(ctx, "groups/"+url.PathEscape(id)+"/log.audit", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Index reindexes a group.
func (s *GroupsService) Index(ctx context.Context, id string) error {
	return s.client.post(ctx, "groups/"+url.PathEscape(id)+"/index", struct{}{}, nil)
}
