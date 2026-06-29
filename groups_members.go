package gerrit

import (
	"context"
	"net/url"
)

// MembersInput is the body for bulk add/remove of group members.
type MembersInput struct {
	OneMember string   `json:"_one_member,omitempty"`
	Members   []string `json:"members,omitempty"`
}

// GroupsInput is the body for bulk add/remove of subgroups.
type GroupsInput struct {
	OneGroup string   `json:"_one_group,omitempty"`
	Groups   []string `json:"groups,omitempty"`
}

// ListMembers returns the direct members of a group. Use Members for recursive
// resolution through included groups.
func (s *GroupsService) ListMembers(ctx context.Context, id string) ([]AccountInfo, error) {
	return s.Members(ctx, id, false)
}

// GetMember returns a single member of a group.
func (s *GroupsService) GetMember(ctx context.Context, id, account string) (*AccountInfo, error) {
	var out AccountInfo
	if err := s.client.get(ctx, "groups/"+url.PathEscape(id)+"/members/"+encodeID(account), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddMembers adds one or more accounts to a group and returns the added
// accounts.
func (s *GroupsService) AddMembers(ctx context.Context, id string, accounts ...string) ([]AccountInfo, error) {
	var out []AccountInfo
	if err := s.client.post(ctx, "groups/"+url.PathEscape(id)+"/members", MembersInput{Members: accounts}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveMembers removes one or more accounts from a group.
func (s *GroupsService) RemoveMembers(ctx context.Context, id string, accounts ...string) error {
	return s.client.post(ctx, "groups/"+url.PathEscape(id)+"/members.delete", MembersInput{Members: accounts}, nil)
}

// ListSubgroups returns the groups included in a group.
func (s *GroupsService) ListSubgroups(ctx context.Context, id string) ([]GroupInfo, error) {
	var out []GroupInfo
	if err := s.client.get(ctx, "groups/"+url.PathEscape(id)+"/groups/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddSubgroups includes one or more groups in a group and returns the included
// groups.
func (s *GroupsService) AddSubgroups(ctx context.Context, id string, subgroups ...string) ([]GroupInfo, error) {
	var out []GroupInfo
	if err := s.client.post(ctx, "groups/"+url.PathEscape(id)+"/groups", GroupsInput{Groups: subgroups}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveSubgroups removes one or more included groups from a group.
func (s *GroupsService) RemoveSubgroups(ctx context.Context, id string, subgroups ...string) error {
	return s.client.post(ctx, "groups/"+url.PathEscape(id)+"/groups.delete", GroupsInput{Groups: subgroups}, nil)
}
