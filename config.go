package gerrit

import (
	"context"
	"net/url"
)

// ServerInfo is a subset of GET /config/server/info. Deeply nested,
// deployment-specific sections are exposed as generic maps to stay
// forward-compatible across Gerrit versions.
type ServerInfo struct {
	Accounts     map[string]any `json:"accounts,omitempty"`
	Auth         map[string]any `json:"auth,omitempty"`
	Change       map[string]any `json:"change,omitempty"`
	Download     map[string]any `json:"download,omitempty"`
	Gerrit       GerritInfo     `json:"gerrit,omitempty"`
	Plugin       map[string]any `json:"plugin,omitempty"`
	Receive      map[string]any `json:"receive,omitempty"`
	SSHD         map[string]any `json:"sshd,omitempty"`
	SuggestN     map[string]any `json:"suggest,omitempty"`
	UserAgent    map[string]any `json:"user,omitempty"`
	Submit       map[string]any `json:"submit,omitempty"`
	Note         map[string]any `json:"note_db_enabled,omitempty"`
	Capabilities map[string]any `json:"capabilities,omitempty"`
}

// GerritInfo holds the gerrit.* section of the server info.
type GerritInfo struct {
	AllProjectsName string `json:"all_projects,omitempty"`
	AllUsersName    string `json:"all_users,omitempty"`
	DocURL          string `json:"doc_url,omitempty"`
	ReportBugURL    string `json:"report_bug_url,omitempty"`
	DocSearch       bool   `json:"doc_search,omitempty"`
}

// CacheInfo describes a server cache (GET /config/server/caches/{name}).
type CacheInfo struct {
	Name       string         `json:"name,omitempty"`
	Type       string         `json:"type,omitempty"`
	Entries    CacheEntries   `json:"entries,omitempty"`
	AverageGet string         `json:"average_get,omitempty"`
	HitRatio   map[string]int `json:"hit_ratio,omitempty"`
}

// CacheEntries holds the entry counts of a cache.
type CacheEntries struct {
	Mem   int64  `json:"mem,omitempty"`
	Disk  int64  `json:"disk,omitempty"`
	Space string `json:"space,omitempty"`
}

// CacheOperationInput is the body for POST /config/server/caches/.
type CacheOperationInput struct {
	Operation string   `json:"operation"` // FLUSH_ALL or FLUSH
	Caches    []string `json:"caches,omitempty"`
}

// TaskInfo describes a background task (GET /config/server/tasks/).
type TaskInfo struct {
	ID         string `json:"id,omitempty"`
	State      string `json:"state,omitempty"`
	StartTime  string `json:"start_time,omitempty"`
	Delay      int64  `json:"delay,omitempty"`
	Command    string `json:"command,omitempty"`
	RemoteName string `json:"remote_name,omitempty"`
	Project    string `json:"project,omitempty"`
	QueueName  string `json:"queue_name,omitempty"`
}

// TopMenuEntryInfo is a configured top menu (GET /config/server/top-menus).
type TopMenuEntryInfo struct {
	Name  string        `json:"name,omitempty"`
	Items []TopMenuItem `json:"items,omitempty"`
}

// TopMenuItem is one entry of a TopMenuEntryInfo.
type TopMenuItem struct {
	URL    string `json:"url,omitempty"`
	Name   string `json:"name,omitempty"`
	Target string `json:"target,omitempty"`
	ID     string `json:"id,omitempty"`
}

// SummaryInfo is the response of GET /config/server/summary.
type SummaryInfo struct {
	TaskSummary   map[string]any `json:"task_summary,omitempty"`
	MemSummary    map[string]any `json:"mem_summary,omitempty"`
	ThreadSummary map[string]any `json:"thread_summary,omitempty"`
	JVMSummary    map[string]any `json:"jvm_summary,omitempty"`
}

// GetVersion returns the version of the Gerrit server.
func (s *ConfigService) GetVersion(ctx context.Context) (string, error) {
	var out string
	if err := s.client.get(ctx, "config/server/version", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// GetServerInfo returns the global server configuration.
func (s *ConfigService) GetServerInfo(ctx context.Context) (*ServerInfo, error) {
	var out ServerInfo
	if err := s.client.get(ctx, "config/server/info", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReloadConfig reloads gerrit.config at runtime (admin only).
func (s *ConfigService) ReloadConfig(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.client.post(ctx, "config/server/reload", struct{}{}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ConfirmEmail confirms an email address using a token from a confirmation link.
func (s *ConfigService) ConfirmEmail(ctx context.Context, token string) error {
	return s.client.put(ctx, "config/server/email.confirm", map[string]string{"token": token}, nil)
}

// ListCaches returns all server caches keyed by name.
func (s *ConfigService) ListCaches(ctx context.Context) (map[string]CacheInfo, error) {
	var out map[string]CacheInfo
	if err := s.client.get(ctx, "config/server/caches/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCache returns a single named cache.
func (s *ConfigService) GetCache(ctx context.Context, name string) (*CacheInfo, error) {
	var out CacheInfo
	if err := s.client.get(ctx, "config/server/caches/"+encodeID(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FlushCache flushes a single named cache.
func (s *ConfigService) FlushCache(ctx context.Context, name string) error {
	return s.client.post(ctx, "config/server/caches/"+encodeID(name)+"/flush", struct{}{}, nil)
}

// CacheOperation performs a bulk cache operation (FLUSH_ALL / FLUSH).
func (s *ConfigService) CacheOperation(ctx context.Context, input CacheOperationInput) error {
	return s.client.post(ctx, "config/server/caches/", input, nil)
}

// GetSummary returns a summary of the server state (memory, threads, tasks).
func (s *ConfigService) GetSummary(ctx context.Context, jvm bool) (*SummaryInfo, error) {
	q := url.Values{}
	boolFlag(q, "jvm", jvm)
	var out SummaryInfo
	if err := s.client.get(ctx, "config/server/summary", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListTasks returns the background tasks visible to the caller.
func (s *ConfigService) ListTasks(ctx context.Context) ([]TaskInfo, error) {
	var out []TaskInfo
	if err := s.client.get(ctx, "config/server/tasks/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetTask returns a single background task.
func (s *ConfigService) GetTask(ctx context.Context, id string) (*TaskInfo, error) {
	var out TaskInfo
	if err := s.client.get(ctx, "config/server/tasks/"+encodeID(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteTask cancels a background task.
func (s *ConfigService) DeleteTask(ctx context.Context, id string) error {
	return s.client.delete(ctx, "config/server/tasks/"+encodeID(id), nil)
}

// ListTopMenus returns the configured top menu entries.
func (s *ConfigService) ListTopMenus(ctx context.Context) ([]TopMenuEntryInfo, error) {
	var out []TopMenuEntryInfo
	if err := s.client.get(ctx, "config/server/top-menus", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDefaultPreferences returns the server-wide default user preferences.
func (s *ConfigService) GetDefaultPreferences(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.client.get(ctx, "config/server/preferences", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetDefaultPreferences sets the server-wide default user preferences.
func (s *ConfigService) SetDefaultPreferences(ctx context.Context, prefs map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.put(ctx, "config/server/preferences", prefs, &out); err != nil {
		return nil, err
	}
	return out, nil
}
