package gerrit

// ── Response types ────────────────────────────────────────────────────────────

// ProjectInfo is the Gerrit REST API project descriptor.
type ProjectInfo struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Parent      string            `json:"parent"`
	Description string            `json:"description"`
	State       string            `json:"state"`
	Branches    map[string]string `json:"branches"`
}

// ProjectAccessInfo is the response from GET /projects/{id}/access.
type ProjectAccessInfo struct {
	Revision      string                       `json:"revision,omitempty"`
	InheritsFrom  ProjectInfo                  `json:"inherits_from,omitempty"`
	Local         map[string]AccessSectionInfo `json:"local,omitempty"`
	Inherited     map[string]AccessSectionInfo `json:"inherited,omitempty"`
	Groups        map[string]GroupInfo         `json:"groups,omitempty"`
	IsOwner       bool                         `json:"is_owner,omitempty"`
	OwnerOf       []string                     `json:"owner_of,omitempty"`
	CanUpload     bool                         `json:"can_upload,omitempty"`
	CanAdd        bool                         `json:"can_add,omitempty"`
	ConfigVisible bool                         `json:"config_visible,omitempty"`
}

// AccessSectionInfo holds permissions for one ref pattern.
type AccessSectionInfo struct {
	Permissions map[string]PermissionInfo `json:"permissions,omitempty"`
}

// PermissionInfo describes one permission (e.g. push, read, label-Code-Review).
type PermissionInfo struct {
	Label     string                    `json:"label,omitempty"`
	Exclusive bool                      `json:"exclusive,omitempty"`
	Rules     map[string]PermissionRule `json:"rules,omitempty"`
}

// PermissionRule is a single grant/deny/block entry keyed by group hash.
type PermissionRule struct {
	Action string `json:"action,omitempty"` // ALLOW, DENY, BLOCK
	Min    int    `json:"min,omitempty"`
	Max    int    `json:"max,omitempty"`
	Force  bool   `json:"force,omitempty"`
}

// GroupInfo is the group reference returned inside access responses.
type GroupInfo struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

// AccountCapabilities is the capability map from GET /accounts/self/capabilities.
type AccountCapabilities map[string]interface{}

// AccountInfo is the Gerrit REST API account descriptor.
// Fields populated depend on the requested 'o=' options (DETAILS, ALL_EMAILS, …).
type AccountInfo struct {
	AccountID    int      `json:"_account_id"`
	Name         string   `json:"name,omitempty"`
	Email        string   `json:"email,omitempty"`
	Username     string   `json:"username,omitempty"`
	Status       string   `json:"status,omitempty"`
	Inactive     bool     `json:"inactive,omitempty"`
	Tags         []string `json:"tags,omitempty"`           // e.g. "SERVICE_USER"
	MoreAccounts bool     `json:"_more_accounts,omitempty"` // set on the last item when paginated
}

// GroupDetailInfo is the full descriptor returned by GET /groups/{id}.
// We keep it minimal — only fields the project actually consumes.
type GroupDetailInfo struct {
	ID          string                 `json:"id,omitempty"`       // UUID (stable across renames)
	GroupID     int                    `json:"group_id,omitempty"` // numeric ID
	Name        string                 `json:"name,omitempty"`
	Description string                 `json:"description,omitempty"`
	URL         string                 `json:"url,omitempty"`
	Owner       string                 `json:"owner,omitempty"`
	OwnerID     string                 `json:"owner_id,omitempty"`
	Options     map[string]interface{} `json:"options,omitempty"`
}

// AccessCheckInfo is the response from GET /projects/{id}/check.access.
type AccessCheckInfo struct {
	Message string `json:"message,omitempty"`
	Status  int    `json:"status"` // 200 = allowed, 403 = denied, 404 = not visible
	Debug   string `json:"debug_logs,omitempty"`
}

// ── Input types for write operations ─────────────────────────────────────────

// CreateProjectInput is the request body for PUT /projects/{id}.
type CreateProjectInput struct {
	Parent          string `json:"parent,omitempty"`
	Description     string `json:"description,omitempty"`
	PermissionsOnly bool   `json:"permissions_only,omitempty"`
}

// SetAccessInput is the request body for POST /projects/{id}/access.
type SetAccessInput struct {
	Add    map[string]AccessSectionInput `json:"add,omitempty"`
	Remove map[string]AccessSectionInput `json:"remove,omitempty"`
}

// AccessSectionInput is one entry in SetAccessInput.
type AccessSectionInput struct {
	Permissions map[string]PermissionInput `json:"permissions"`
}

// PermissionInput describes one permission to add or replace.
type PermissionInput struct {
	Exclusive bool                           `json:"exclusive,omitempty"`
	Rules     map[string]PermissionRuleInput `json:"rules"`
}

// PermissionRuleInput is a single rule in PermissionInput.
type PermissionRuleInput struct {
	Action string `json:"action"`
	Force  bool   `json:"force,omitempty"`
	Min    *int   `json:"min,omitempty"`
	Max    *int   `json:"max,omitempty"`
}
