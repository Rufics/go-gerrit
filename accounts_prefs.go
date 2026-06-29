package gerrit

import "context"

// ProjectWatchInfo describes a watched project notification configuration.
type ProjectWatchInfo struct {
	Project                string `json:"project,omitempty"`
	Filter                 string `json:"filter,omitempty"`
	NotifyNewChanges       bool   `json:"notify_new_changes,omitempty"`
	NotifyNewPatchSets     bool   `json:"notify_new_patch_sets,omitempty"`
	NotifyAllComments      bool   `json:"notify_all_comments,omitempty"`
	NotifySubmittedChanges bool   `json:"notify_submitted_changes,omitempty"`
	NotifyAbandonedChanges bool   `json:"notify_abandoned_changes,omitempty"`
}

// GetPreferences returns the general user preferences of an account.
// Preferences are returned as a generic map to remain compatible across Gerrit
// versions.
func (s *AccountsService) GetPreferences(ctx context.Context, id string) (map[string]any, error) {
	return s.getPrefs(ctx, id, "preferences")
}

// SetPreferences sets the general user preferences of an account.
func (s *AccountsService) SetPreferences(ctx context.Context, id string, prefs map[string]any) (map[string]any, error) {
	return s.putPrefs(ctx, id, "preferences", prefs)
}

// GetDiffPreferences returns the diff preferences of an account.
func (s *AccountsService) GetDiffPreferences(ctx context.Context, id string) (map[string]any, error) {
	return s.getPrefs(ctx, id, "preferences.diff")
}

// SetDiffPreferences sets the diff preferences of an account.
func (s *AccountsService) SetDiffPreferences(ctx context.Context, id string, prefs map[string]any) (map[string]any, error) {
	return s.putPrefs(ctx, id, "preferences.diff", prefs)
}

// GetEditPreferences returns the edit preferences of an account.
func (s *AccountsService) GetEditPreferences(ctx context.Context, id string) (map[string]any, error) {
	return s.getPrefs(ctx, id, "preferences.edit")
}

// SetEditPreferences sets the edit preferences of an account.
func (s *AccountsService) SetEditPreferences(ctx context.Context, id string, prefs map[string]any) (map[string]any, error) {
	return s.putPrefs(ctx, id, "preferences.edit", prefs)
}

func (s *AccountsService) getPrefs(ctx context.Context, id, kind string) (map[string]any, error) {
	var out map[string]any
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/"+kind, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *AccountsService) putPrefs(ctx context.Context, id, kind string, prefs map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.put(ctx, "accounts/"+encodeID(id)+"/"+kind, prefs, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetWatchedProjects returns the projects watched by an account.
func (s *AccountsService) GetWatchedProjects(ctx context.Context, id string) ([]ProjectWatchInfo, error) {
	var out []ProjectWatchInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/watched.projects", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddWatchedProjects adds project watches and returns the resulting list.
func (s *AccountsService) AddWatchedProjects(ctx context.Context, id string, watches []ProjectWatchInfo) ([]ProjectWatchInfo, error) {
	var out []ProjectWatchInfo
	if err := s.client.post(ctx, "accounts/"+encodeID(id)+"/watched.projects", watches, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteWatchedProjects removes project watches.
func (s *AccountsService) DeleteWatchedProjects(ctx context.Context, id string, watches []ProjectWatchInfo) error {
	return s.client.post(ctx, "accounts/"+encodeID(id)+"/watched.projects:delete", watches, nil)
}
