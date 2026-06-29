package gerrit

import "context"

// EmailInfo describes an email address registered to an account.
type EmailInfo struct {
	Email               string `json:"email"`
	Preferred           bool   `json:"preferred,omitempty"`
	PendingConfirmation bool   `json:"pending_confirmation,omitempty"`
}

// EmailInput is the body for registering an email address.
type EmailInput struct {
	Email          string `json:"email,omitempty"`
	Preferred      bool   `json:"preferred,omitempty"`
	NoConfirmation bool   `json:"no_confirmation,omitempty"`
}

// SSHKeyInfo describes an account SSH key.
type SSHKeyInfo struct {
	Seq          int    `json:"seq"`
	SSHPublicKey string `json:"ssh_public_key,omitempty"`
	EncodedKey   string `json:"encoded_key,omitempty"`
	Algorithm    string `json:"algorithm,omitempty"`
	Comment      string `json:"comment,omitempty"`
	Valid        bool   `json:"valid,omitempty"`
}

// GpgKeyInfo describes an account GPG key.
type GpgKeyInfo struct {
	ID          string   `json:"id,omitempty"`
	Fingerprint string   `json:"fingerprint,omitempty"`
	UserIDs     []string `json:"user_ids,omitempty"`
	Key         string   `json:"key,omitempty"`
	Status      string   `json:"status,omitempty"`
	Problems    []string `json:"problems,omitempty"`
}

// GpgKeysInput adds and/or deletes GPG keys in one request.
type GpgKeysInput struct {
	Add    []string `json:"add,omitempty"`
	Delete []string `json:"delete,omitempty"`
}

// ListEmails returns the email addresses of an account.
func (s *AccountsService) ListEmails(ctx context.Context, id string) ([]EmailInfo, error) {
	var out []EmailInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/emails", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetEmail returns a single email address of an account.
func (s *AccountsService) GetEmail(ctx context.Context, id, email string) (*EmailInfo, error) {
	var out EmailInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/emails/"+encodeID(email), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateEmail registers a new email address for an account.
func (s *AccountsService) CreateEmail(ctx context.Context, id, email string, input EmailInput) (*EmailInfo, error) {
	var out EmailInfo
	if err := s.client.put(ctx, "accounts/"+encodeID(id)+"/emails/"+encodeID(email), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteEmail removes an email address from an account.
func (s *AccountsService) DeleteEmail(ctx context.Context, id, email string) error {
	return s.client.delete(ctx, "accounts/"+encodeID(id)+"/emails/"+encodeID(email), nil)
}

// SetPreferredEmail marks an email address as the account's preferred one.
func (s *AccountsService) SetPreferredEmail(ctx context.Context, id, email string) error {
	return s.client.put(ctx, "accounts/"+encodeID(id)+"/emails/"+encodeID(email)+"/preferred", struct{}{}, nil)
}

// ListSSHKeys returns the SSH keys of an account.
func (s *AccountsService) ListSSHKeys(ctx context.Context, id string) ([]SSHKeyInfo, error) {
	var out []SSHKeyInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/sshkeys", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSSHKey returns a single SSH key by sequence number.
func (s *AccountsService) GetSSHKey(ctx context.Context, id string, seq int) (*SSHKeyInfo, error) {
	var out SSHKeyInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/sshkeys/"+itoa(seq), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddSSHKey adds an SSH public key (raw "ssh-rsa AAAA... comment" text).
func (s *AccountsService) AddSSHKey(ctx context.Context, id, publicKey string) (*SSHKeyInfo, error) {
	var out SSHKeyInfo
	if err := s.client.postRaw(ctx, "accounts/"+encodeID(id)+"/sshkeys", []byte(publicKey), "text/plain", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteSSHKey removes an SSH key by sequence number.
func (s *AccountsService) DeleteSSHKey(ctx context.Context, id string, seq int) error {
	return s.client.delete(ctx, "accounts/"+encodeID(id)+"/sshkeys/"+itoa(seq), nil)
}

// ListGPGKeys returns the GPG keys of an account, keyed by key id.
func (s *AccountsService) ListGPGKeys(ctx context.Context, id string) (map[string]GpgKeyInfo, error) {
	var out map[string]GpgKeyInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/gpgkeys", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetGPGKey returns a single GPG key.
func (s *AccountsService) GetGPGKey(ctx context.Context, id, gpgKeyID string) (*GpgKeyInfo, error) {
	var out GpgKeyInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/gpgkeys/"+encodeID(gpgKeyID), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddGPGKeys adds and/or deletes GPG keys, returning the resulting key set.
func (s *AccountsService) AddGPGKeys(ctx context.Context, id string, input GpgKeysInput) (map[string]GpgKeyInfo, error) {
	var out map[string]GpgKeyInfo
	if err := s.client.post(ctx, "accounts/"+encodeID(id)+"/gpgkeys", input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteGPGKey removes a single GPG key.
func (s *AccountsService) DeleteGPGKey(ctx context.Context, id, gpgKeyID string) error {
	return s.client.delete(ctx, "accounts/"+encodeID(id)+"/gpgkeys/"+encodeID(gpgKeyID), nil)
}
