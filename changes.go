package gerrit

import (
	"context"
	"net/url"
)

// ChangeQueryOptions parameterises a change query.
type ChangeQueryOptions struct {
	Query   string   // q=  : Gerrit change query (e.g. "status:open owner:self")
	Limit   int      // n=
	Start   int      // S=
	NoLimit bool     // no-limit : remove the server's default result cap
	Options []string // o=  : CURRENT_REVISION, DETAILED_LABELS, MESSAGES, …
}

func optionValues(options []string) url.Values {
	q := url.Values{}
	for _, o := range options {
		if o != "" {
			q.Add("o", o)
		}
	}
	return q
}

// Query returns one page of changes matching the query.
func (s *ChangesService) Query(ctx context.Context, opts ChangeQueryOptions) ([]ChangeInfo, error) {
	q := listQuery(opts.Query, opts.Limit, opts.Start, opts.Options...)
	boolFlag(q, "no-limit", opts.NoLimit)
	var out []ChangeInfo
	if err := s.client.get(ctx, "changes/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// QueryMulti runs several queries in one request and returns one result list per
// query, in order (Gerrit's repeated-q array-of-arrays response).
func (s *ChangesService) QueryMulti(ctx context.Context, queries []string, opts ListOptions) ([][]ChangeInfo, error) {
	q := url.Values{}
	for _, query := range queries {
		q.Add("q", query)
	}
	if opts.Limit > 0 {
		q.Set("n", itoa(opts.Limit))
	}
	if opts.Start > 0 {
		q.Set("S", itoa(opts.Start))
	}
	for _, o := range opts.Options {
		if o != "" {
			q.Add("o", o)
		}
	}
	boolFlag(q, "no-limit", opts.NoLimit)
	var out [][]ChangeInfo
	if err := s.client.get(ctx, "changes/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// changePager returns a fetch closure for offset pagination over a query.
func (s *ChangesService) changePager(ctx context.Context, query string, opts ListOptions) func(int) ([]ChangeInfo, bool, error) {
	pageSize := opts.Limit
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	return func(start int) ([]ChangeInfo, bool, error) {
		page, err := s.Query(ctx, ChangeQueryOptions{Query: query, Limit: pageSize, Start: start, NoLimit: opts.NoLimit, Options: opts.Options})
		if err != nil {
			return nil, false, err
		}
		more := false
		if n := len(page); n > 0 {
			more = page[n-1].MoreChanges
			page[n-1].MoreChanges = false
		}
		return page, more, nil
	}
}

// QueryAll returns every change matching the query, following pagination.
func (s *ChangesService) QueryAll(ctx context.Context, query string, options ...string) ([]ChangeInfo, error) {
	return listAllPages(s.changePager(ctx, query, ListOptions{Options: options}))
}

// QueryIter streams every matching change one page at a time, invoking yield per
// page without accumulating the full result set — suited to large result sets.
func (s *ChangesService) QueryIter(ctx context.Context, query string, opts ListOptions, yield func([]ChangeInfo) error) error {
	return iterPages(s.changePager(ctx, query, opts), yield)
}

// Get returns a change by id (numeric, Change-Id, or project~branch~Change-Id).
func (s *ChangesService) Get(ctx context.Context, id string, options ...string) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id), optionValues(options), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDetail returns a change with labels, detailed accounts and messages
// included by default.
func (s *ChangesService) GetDetail(ctx context.Context, id string, options ...string) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/detail", optionValues(options), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a new change.
func (s *ChangesService) Create(ctx context.Context, input ChangeInput) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.post(ctx, "changes/", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a change (only NEW/ABANDONED changes, with permission).
func (s *ChangesService) Delete(ctx context.Context, id string) error {
	return s.client.delete(ctx, "changes/"+encodeID(id), nil)
}

// GetTopic returns the topic of a change.
func (s *ChangesService) GetTopic(ctx context.Context, id string) (string, error) {
	var out string
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/topic", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetTopic sets the topic of a change.
func (s *ChangesService) SetTopic(ctx context.Context, id, topic string) (string, error) {
	var out string
	if err := s.client.put(ctx, "changes/"+encodeID(id)+"/topic", TopicInput{Topic: topic}, &out); err != nil {
		return "", err
	}
	return out, nil
}

// DeleteTopic clears the topic of a change.
func (s *ChangesService) DeleteTopic(ctx context.Context, id string) error {
	return s.client.delete(ctx, "changes/"+encodeID(id)+"/topic", nil)
}

// GetHashtags returns the hashtags of a change.
func (s *ChangesService) GetHashtags(ctx context.Context, id string) ([]string, error) {
	var out []string
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/hashtags", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetHashtags adds and/or removes hashtags and returns the resulting set.
func (s *ChangesService) SetHashtags(ctx context.Context, id string, input HashtagsInput) ([]string, error) {
	var out []string
	if err := s.client.post(ctx, "changes/"+encodeID(id)+"/hashtags", input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Abandon abandons a change.
func (s *ChangesService) Abandon(ctx context.Context, id string, input AbandonInput) (*ChangeInfo, error) {
	return s.changeAction(ctx, id, "abandon", input)
}

// Restore restores an abandoned change.
func (s *ChangesService) Restore(ctx context.Context, id string, input RestoreInput) (*ChangeInfo, error) {
	return s.changeAction(ctx, id, "restore", input)
}

// Move moves a change to another branch.
func (s *ChangesService) Move(ctx context.Context, id string, input MoveInput) (*ChangeInfo, error) {
	return s.changeAction(ctx, id, "move", input)
}

// Rebase rebases a change on the tip of its target branch (or input.Base).
func (s *ChangesService) Rebase(ctx context.Context, id string, input RebaseInput) (*ChangeInfo, error) {
	return s.changeAction(ctx, id, "rebase", input)
}

// Revert creates a change reverting the given (merged) change.
func (s *ChangesService) Revert(ctx context.Context, id string, input RevertInput) (*ChangeInfo, error) {
	return s.changeAction(ctx, id, "revert", input)
}

// Submit submits a change.
func (s *ChangesService) Submit(ctx context.Context, id string, input SubmitInput) (*ChangeInfo, error) {
	return s.changeAction(ctx, id, "submit", input)
}

func (s *ChangesService) changeAction(ctx context.Context, id, action string, input any) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.post(ctx, "changes/"+encodeID(id)+"/"+action, input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SubmittedTogether returns the changes that would be submitted together with
// this one.
func (s *ChangesService) SubmittedTogether(ctx context.Context, id string, options ...string) ([]ChangeInfo, error) {
	var out []ChangeInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/submitted_together", optionValues(options), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListMessages returns the messages posted on a change.
func (s *ChangesService) ListMessages(ctx context.Context, id string) ([]ChangeMessageInfo, error) {
	var out []ChangeMessageInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/messages", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetIncludedIn returns the branches and tags a change is included in.
func (s *ChangesService) GetIncludedIn(ctx context.Context, id string) (*IncludedInInfo, error) {
	var out IncludedInInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/in", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListComments returns all published comments of a change keyed by file path.
func (s *ChangesService) ListComments(ctx context.Context, id string) (map[string][]CommentInfo, error) {
	return s.changeComments(ctx, id, "comments")
}

// ListRobotComments returns all robot comments of a change keyed by file path.
func (s *ChangesService) ListRobotComments(ctx context.Context, id string) (map[string][]CommentInfo, error) {
	return s.changeComments(ctx, id, "robotcomments")
}

// ListDrafts returns the calling user's draft comments keyed by file path.
func (s *ChangesService) ListDrafts(ctx context.Context, id string) (map[string][]CommentInfo, error) {
	return s.changeComments(ctx, id, "drafts")
}

func (s *ChangesService) changeComments(ctx context.Context, id, kind string) (map[string][]CommentInfo, error) {
	var out map[string][]CommentInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/"+kind, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetAttentionSet returns the attention set of a change.
func (s *ChangesService) GetAttentionSet(ctx context.Context, id string) (map[string]AttentionSetInfo, error) {
	var out map[string]AttentionSetInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/attention", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddToAttentionSet adds a user to the attention set.
func (s *ChangesService) AddToAttentionSet(ctx context.Context, id string, input AttentionSetInput) (*AccountInfo, error) {
	var out AccountInfo
	if err := s.client.post(ctx, "changes/"+encodeID(id)+"/attention", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveFromAttentionSet removes a user from the attention set.
func (s *ChangesService) RemoveFromAttentionSet(ctx context.Context, id, user string, input AttentionSetInput) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/attention/"+encodeID(user)+"/delete", input, nil)
}

// Index reindexes a change.
func (s *ChangesService) Index(ctx context.Context, id string) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/index", struct{}{}, nil)
}

// Check runs consistency checks on a change and returns the (possibly fixed)
// change info.
func (s *ChangesService) Check(ctx context.Context, id string) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/check", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
