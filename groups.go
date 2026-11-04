package gerrit

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// GroupInput is the request body for creating or updating a group.
type GroupInput struct {
	Name         string   `json:"name,omitempty"`
	UUID         string   `json:"uuid,omitempty"`
	Description  string   `json:"description,omitempty"`
	VisibleToAll bool     `json:"visible_to_all,omitempty"`
	OwnerID      string   `json:"owner_id,omitempty"`
	Members      []string `json:"members,omitempty"`
}

// Get returns the group identified by id (name, UUID or legacy numeric id).
// A missing group yields an *APIError with StatusCode 404 (errors.Is ErrNotFound).
func (s *GroupsService) Get(ctx context.Context, id string) (*GroupInfo, error) {
	var out GroupInfo
	if err := s.client.get(ctx, "groups/"+encodeID(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDetail returns the detailed descriptor (UUID, owner, options) of a group.
func (s *GroupsService) GetDetail(ctx context.Context, id string) (*GroupDetailInfo, error) {
	var out GroupDetailInfo
	if err := s.client.get(ctx, "groups/"+encodeID(id)+"/detail", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Members returns the accounts that are members of the group. When recursive is
// true, members of included groups are resolved into the flat list.
func (s *GroupsService) Members(ctx context.Context, id string, recursive bool) ([]AccountInfo, error) {
	q := url.Values{}
	boolFlag(q, "recursive", recursive)
	var out []AccountInfo
	if err := s.client.get(ctx, "groups/"+encodeID(id)+"/members/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create creates a new internal group.
func (s *GroupsService) Create(ctx context.Context, name string, input GroupInput) (*GroupInfo, error) {
	var out GroupInfo
	if err := s.client.put(ctx, "groups/"+encodeID(name), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Ensure creates the group if it does not already exist. It is idempotent and
// tolerates concurrent creators: a conflict (HTTP 409) from a competing
// creation is treated as success. Built-in pseudo-groups (prefixed "global:")
// are skipped.
func (s *GroupsService) Ensure(ctx context.Context, name string) error {
	if strings.HasPrefix(name, "global:") {
		return nil
	}
	if _, err := s.Get(ctx, name); err == nil {
		return nil
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	var out GroupInfo
	err := s.client.put(ctx, "groups/"+encodeID(name), GroupInput{}, &out)
	if errors.Is(err, ErrConflict) {
		return nil
	}
	return err
}

// Delete removes a group (requires Gerrit's group deletion to be enabled). It is
// idempotent: a missing group is treated as success. Built-in pseudo-groups
// (prefixed "global:") are skipped. When deletion is disabled server-side a
// descriptive error wrapping the underlying *APIError is returned.
func (s *GroupsService) Delete(ctx context.Context, name string) error {
	if strings.HasPrefix(name, "global:") {
		return nil
	}
	err := s.client.delete(ctx, "groups/"+encodeID(name), nil)
	if err == nil {
		return nil
	}
	if apiErr, ok := AsAPIError(err); ok && apiErr.StatusCode == 404 {
		body := strings.ToLower(strings.TrimSpace(apiErr.Body))
		if strings.Contains(body, "not found") {
			return nil
		}
		if strings.Contains(body, "deletion of group is not enabled") {
			return fmt.Errorf("group deletion is disabled in Gerrit (set groups.enableDeleteGroup=true in gerrit.config): %w", err)
		}
	}
	return err
}
