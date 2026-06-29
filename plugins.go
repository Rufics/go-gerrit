package gerrit

import (
	"context"
	"net/url"
)

// PluginInfo describes an installed plugin.
type PluginInfo struct {
	ID         string `json:"id,omitempty"`
	Version    string `json:"version,omitempty"`
	IndexURL   string `json:"index_url,omitempty"`
	Filename   string `json:"filename,omitempty"`
	Disabled   bool   `json:"disabled,omitempty"`
	APIVersion string `json:"api_version,omitempty"`
}

// PluginInput is the body for installing a plugin from a URL.
type PluginInput struct {
	URL string `json:"url,omitempty"`
}

// List returns the installed plugins keyed by id. When all is true, disabled
// plugins are included.
func (s *PluginsService) List(ctx context.Context, all bool) (map[string]PluginInfo, error) {
	q := url.Values{}
	boolFlag(q, "all", all)
	var out map[string]PluginInfo
	if err := s.client.get(ctx, "plugins/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetStatus returns the status of a single plugin.
func (s *PluginsService) GetStatus(ctx context.Context, id string) (*PluginInfo, error) {
	var out PluginInfo
	if err := s.client.get(ctx, "plugins/"+encodeID(id)+"/gerrit~status", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Install installs (or reinstalls) a plugin, loading the artifact from
// input.URL. Returns the resulting plugin info.
func (s *PluginsService) Install(ctx context.Context, name string, input PluginInput) (*PluginInfo, error) {
	var out PluginInfo
	if err := s.client.put(ctx, "plugins/"+encodeID(name), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Enable enables a previously disabled plugin.
func (s *PluginsService) Enable(ctx context.Context, name string) (*PluginInfo, error) {
	return s.pluginAction(ctx, name, "enable")
}

// Disable disables a plugin.
func (s *PluginsService) Disable(ctx context.Context, name string) (*PluginInfo, error) {
	return s.pluginAction(ctx, name, "disable")
}

// Reload reloads a plugin.
func (s *PluginsService) Reload(ctx context.Context, name string) (*PluginInfo, error) {
	return s.pluginAction(ctx, name, "reload")
}

func (s *PluginsService) pluginAction(ctx context.Context, name, action string) (*PluginInfo, error) {
	var out PluginInfo
	if err := s.client.post(ctx, "plugins/"+encodeID(name)+"/gerrit~"+action, struct{}{}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
