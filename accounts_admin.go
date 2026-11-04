package gerrit

import (
	"context"
	"net/http"
)

// AccountExternalIDInfo describes an external identity linked to an account.
type AccountExternalIDInfo struct {
	Identity     string `json:"identity"`
	EmailAddress string `json:"email_address,omitempty"`
	Trusted      bool   `json:"trusted,omitempty"`
	CanDelete    bool   `json:"can_delete,omitempty"`
}

// HTTPPasswordInput sets or generates an account HTTP password.
type HTTPPasswordInput struct {
	GenerateNew  bool   `json:"generate,omitempty"`
	HTTPPassword string `json:"http_password,omitempty"`
}

// OAuthTokenInfo holds an account's OAuth access token.
type OAuthTokenInfo struct {
	Username     string `json:"username,omitempty"`
	ResourceHost string `json:"resource_host,omitempty"`
	AccessToken  string `json:"access_token,omitempty"`
	ProviderID   string `json:"provider_id,omitempty"`
	ExpiresAt    string `json:"expires_at,omitempty"`
	Type         string `json:"type,omitempty"`
}

// GetName returns the full name of an account.
func (s *AccountsService) GetName(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/name", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetName sets the full name of an account and returns the new value.
func (s *AccountsService) SetName(ctx context.Context, id, name string) (string, error) {
	var out string
	if err := s.client.put(ctx, "accounts/"+encodeID(id)+"/name", map[string]string{"name": name}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// DeleteName clears the full name of an account.
func (s *AccountsService) DeleteName(ctx context.Context, id string) error {
	return s.client.delete(ctx, "accounts/"+encodeID(id)+"/name", nil)
}

// GetUsername returns the username of an account.
func (s *AccountsService) GetUsername(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/username", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetUsername sets the username of an account (only possible once on most
// servers) and returns the new value.
func (s *AccountsService) SetUsername(ctx context.Context, id, username string) (string, error) {
	var out string
	if err := s.client.put(ctx, "accounts/"+encodeID(id)+"/username", map[string]string{"username": username}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// IsActive reports whether an account is active (HTTP 200) or not (HTTP 204).
func (s *AccountsService) IsActive(ctx context.Context, id string) (bool, error) {
	_, _, status, err := s.client.callBytes(ctx, http.MethodGet, "accounts/"+encodeID(id)+"/active", nil, nil, &callConfig{})
	if err != nil {
		return false, err
	}
	return status == http.StatusOK, nil
}

// SetActive marks an account as active.
func (s *AccountsService) SetActive(ctx context.Context, id string) error {
	return s.client.put(ctx, "accounts/"+encodeID(id)+"/active", nil, nil)
}

// DeleteActive marks an account as inactive.
func (s *AccountsService) DeleteActive(ctx context.Context, id string) error {
	return s.client.delete(ctx, "accounts/"+encodeID(id)+"/active", nil)
}

// GetStatus returns the status string of an account.
func (s *AccountsService) GetStatus(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/status", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetStatus sets the status string of an account.
func (s *AccountsService) SetStatus(ctx context.Context, id, status string) (string, error) {
	var out string
	if err := s.client.put(ctx, "accounts/"+encodeID(id)+"/status", map[string]string{"status": status}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetDisplayName sets the display name of an account.
func (s *AccountsService) SetDisplayName(ctx context.Context, id, displayName string) (string, error) {
	var out string
	if err := s.client.put(ctx, "accounts/"+encodeID(id)+"/displayname", map[string]string{"display_name": displayName}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetHTTPPassword sets or (when input.GenerateNew is true) generates a new HTTP
// password, returning the new value.
func (s *AccountsService) SetHTTPPassword(ctx context.Context, id string, input HTTPPasswordInput) (string, error) {
	var out string
	if err := s.client.put(ctx, "accounts/"+encodeID(id)+"/password.http", input, &out); err != nil {
		return "", err
	}
	return out, nil
}

// DeleteHTTPPassword removes the HTTP password of an account.
func (s *AccountsService) DeleteHTTPPassword(ctx context.Context, id string) error {
	return s.client.delete(ctx, "accounts/"+encodeID(id)+"/password.http", nil)
}

// GetOAuthToken returns the OAuth access token of an account (when OAuth is in
// use).
func (s *AccountsService) GetOAuthToken(ctx context.Context, id string) (*OAuthTokenInfo, error) {
	var out OAuthTokenInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/oauthtoken", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListExternalIDs returns the external identities of the authenticated account.
func (s *AccountsService) ListExternalIDs(ctx context.Context, id string) ([]AccountExternalIDInfo, error) {
	var out []AccountExternalIDInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/external.ids", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteExternalIDs removes external identities from an account.
func (s *AccountsService) DeleteExternalIDs(ctx context.Context, id string, externalIDs ...string) error {
	return s.client.post(ctx, "accounts/"+encodeID(id)+"/external.ids:delete", externalIDs, nil)
}
