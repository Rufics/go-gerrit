package gerrit

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// AccountInput is the request body for creating or updating an account.
type AccountInput struct {
	Username     string   `json:"username,omitempty"`
	Name         string   `json:"name,omitempty"`
	DisplayName  string   `json:"display_name,omitempty"`
	Email        string   `json:"email,omitempty"`
	SSHKey       string   `json:"ssh_key,omitempty"`
	HTTPPassword string   `json:"http_password,omitempty"`
	Groups       []string `json:"groups,omitempty"`
}

// GetSelf returns the authenticated account. It is the canonical way to verify
// that the configured credentials are accepted by the server.
func (s *AccountsService) GetSelf(ctx context.Context) (*AccountInfo, error) {
	return s.Get(ctx, "self")
}

// Get returns the account identified by id (numeric id, username, email or
// "self").
func (s *AccountsService) Get(ctx context.Context, id string) (*AccountInfo, error) {
	var out AccountInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDetail returns the account with extended fields (registration date,
// secondary emails, …).
func (s *AccountsService) GetDetail(ctx context.Context, id string) (*AccountInfo, error) {
	var out AccountInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(id)+"/detail", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Query returns one page of accounts matching the query (Gerrit account query
// syntax, e.g. "is:active").
func (s *AccountsService) Query(ctx context.Context, query string, opts ListOptions) ([]AccountInfo, error) {
	q := listQuery(query, opts.Limit, opts.Start, opts.Options...)
	boolFlag(q, "no-limit", opts.NoLimit)
	var out []AccountInfo
	if err := s.client.get(ctx, "accounts/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// accountPager returns a fetch closure for offset pagination over a query.
func (s *AccountsService) accountPager(ctx context.Context, query string, opts ListOptions) func(int) ([]AccountInfo, bool, error) {
	pageSize := opts.Limit
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	return func(start int) ([]AccountInfo, bool, error) {
		page, err := s.Query(ctx, query, ListOptions{Limit: pageSize, Start: start, NoLimit: opts.NoLimit, Options: opts.Options})
		if err != nil {
			return nil, false, err
		}
		more := false
		if n := len(page); n > 0 {
			more = page[n-1].MoreAccounts
			page[n-1].MoreAccounts = false
		}
		return page, more, nil
	}
}

// QueryAll returns every account matching the query, transparently following
// pagination. options are repeated o= flags (e.g. "DETAILS", "ALL_EMAILS").
func (s *AccountsService) QueryAll(ctx context.Context, query string, options ...string) ([]AccountInfo, error) {
	return listAllPages(s.accountPager(ctx, query, ListOptions{Options: options}))
}

// QueryIter streams every matching account one page at a time, invoking yield
// per page without accumulating the full result set.
func (s *AccountsService) QueryIter(ctx context.Context, query string, opts ListOptions, yield func([]AccountInfo) error) error {
	return iterPages(s.accountPager(ctx, query, opts), yield)
}

// Create creates a new account with the given username. Returns the created
// account.
func (s *AccountsService) Create(ctx context.Context, username string, input AccountInput) (*AccountInfo, error) {
	var out AccountInfo
	if err := s.client.put(ctx, "accounts/"+encodeID(username), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCapabilities returns the capabilities of the authenticated account. When
// names is non-empty only those capabilities are queried.
func (s *AccountsService) GetCapabilities(ctx context.Context, names ...string) (AccountCapabilities, error) {
	q := url.Values{}
	for _, n := range names {
		if n != "" {
			q.Add("q", n)
		}
	}
	var out AccountCapabilities
	if err := s.client.get(ctx, "accounts/self/capabilities", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// HasCapability reports whether the authenticated account holds the named
// global capability.
func (s *AccountsService) HasCapability(ctx context.Context, name string) (bool, error) {
	if name == "" {
		return false, fmt.Errorf("gerrit: empty capability name")
	}
	caps, err := s.GetCapabilities(ctx, name)
	if err != nil {
		return false, err
	}
	return caps.Has(name), nil
}

// ListGroups returns the groups the given account belongs to, with nested
// inclusion resolved by Gerrit into a flat list.
func (s *AccountsService) ListGroups(ctx context.Context, accountID string) ([]GroupInfo, error) {
	var out []GroupInfo
	if err := s.client.get(ctx, "accounts/"+encodeID(accountID)+"/groups/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Index reindexes the given account.
func (s *AccountsService) Index(ctx context.Context, accountID string) error {
	return s.client.post(ctx, "accounts/"+encodeID(accountID)+"/index", nil, nil)
}

// Has reports whether the named capability is present and truthy. Gerrit
// returns capability values as either booleans or strings.
func (c AccountCapabilities) Has(name string) bool {
	raw, ok := c[name]
	if !ok {
		return false
	}
	switch v := raw.(type) {
	case bool:
		return v
	case string:
		lower := strings.ToLower(strings.TrimSpace(v))
		return lower == "true" || lower == "yes" || lower == "1"
	default:
		// Range-style capabilities (e.g. queryLimit) are present objects.
		return true
	}
}
