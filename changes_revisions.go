package gerrit

import (
	"context"
	"net/url"
	"strconv"
)

// revPath builds a revision-scoped path: changes/{id}/revisions/{rev}/<suffix>.
// rev may be "current", a patch-set number or a commit SHA.
func revPath(id, rev, suffix string) string {
	p := "changes/" + encodeID(id) + "/revisions/" + encodeID(rev)
	if suffix != "" {
		p += "/" + suffix
	}
	return p
}

// FileListOptions parameterises the revision file list.
type FileListOptions struct {
	Base     string // base= : diff against this patch set
	Parent   int    // parent= : diff against this parent (for merges)
	Reviewed bool   // reviewed : return only the caller's reviewed files
	Query    string // q= : filter file names
}

func (o FileListOptions) values() url.Values {
	q := url.Values{}
	if o.Base != "" {
		q.Set("base", o.Base)
	}
	if o.Parent > 0 {
		q.Set("parent", strconv.Itoa(o.Parent))
	}
	boolFlag(q, "reviewed", o.Reviewed)
	if o.Query != "" {
		q.Set("q", o.Query)
	}
	return q
}

// SetReview posts a review (votes, comments, replies, reviewer and
// attention-set changes) on a revision.
func (s *ChangesService) SetReview(ctx context.Context, id, rev string, input ReviewInput) (*ReviewResult, error) {
	var out ReviewResult
	if err := s.client.post(ctx, revPath(id, rev, "review"), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetReview returns the change as seen for review of the revision.
func (s *ChangesService) GetReview(ctx context.Context, id, rev string) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.get(ctx, revPath(id, rev, "review"), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListFiles returns the files of a revision, keyed by path.
func (s *ChangesService) ListFiles(ctx context.Context, id, rev string, opts FileListOptions) (map[string]FileInfo, error) {
	var out map[string]FileInfo
	if err := s.client.get(ctx, revPath(id, rev, "files/"), opts.values(), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetContent returns the (base64-decoded) content of a file in a revision.
func (s *ChangesService) GetContent(ctx context.Context, id, rev, file string) ([]byte, error) {
	return s.client.getContent(ctx, revPath(id, rev, "files/"+encodeID(file)+"/content"), nil)
}

// GetDiff returns the diff of a single file in a revision.
func (s *ChangesService) GetDiff(ctx context.Context, id, rev, file string) (*DiffInfo, error) {
	var out DiffInfo
	if err := s.client.get(ctx, revPath(id, rev, "files/"+encodeID(file)+"/diff"), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetReviewed marks a file as reviewed by the caller.
func (s *ChangesService) SetReviewed(ctx context.Context, id, rev, file string) error {
	return s.client.put(ctx, revPath(id, rev, "files/"+encodeID(file)+"/reviewed"), nil, nil)
}

// DeleteReviewed clears the caller's reviewed flag on a file.
func (s *ChangesService) DeleteReviewed(ctx context.Context, id, rev, file string) error {
	return s.client.delete(ctx, revPath(id, rev, "files/"+encodeID(file)+"/reviewed"), nil)
}

// GetPatch returns the revision's patch as raw bytes. When zip is true the
// server returns a zip archive; otherwise base64-encoded text is decoded.
func (s *ChangesService) GetPatch(ctx context.Context, id, rev string, zip bool) ([]byte, error) {
	q := url.Values{}
	boolFlag(q, "zip", zip)
	if zip {
		raw, _, _, err := s.client.callBytes(ctx, "GET", revPath(id, rev, "patch"), q, nil, &callConfig{})
		return raw, err
	}
	return s.client.getContent(ctx, revPath(id, rev, "patch"), q)
}

// GetCommit returns the commit of a revision.
func (s *ChangesService) GetCommit(ctx context.Context, id, rev string) (*CommitInfo, error) {
	var out CommitInfo
	if err := s.client.get(ctx, revPath(id, rev, "commit"), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMergeable reports whether a revision merges cleanly into its target.
func (s *ChangesService) GetMergeable(ctx context.Context, id, rev string) (*MergeableInfo, error) {
	var out MergeableInfo
	if err := s.client.get(ctx, revPath(id, rev, "mergeable"), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRelatedChanges returns changes related to a revision.
func (s *ChangesService) GetRelatedChanges(ctx context.Context, id, rev string) (*RelatedChangesInfo, error) {
	var out RelatedChangesInfo
	if err := s.client.get(ctx, revPath(id, rev, "related"), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSubmitType returns the submit type that would be used for a revision.
func (s *ChangesService) GetSubmitType(ctx context.Context, id, rev string) (string, error) {
	var out string
	if err := s.client.get(ctx, revPath(id, rev, "submit_type"), nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// RebaseRevision rebases a specific revision.
func (s *ChangesService) RebaseRevision(ctx context.Context, id, rev string, input RebaseInput) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.post(ctx, revPath(id, rev, "rebase"), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CherryPick cherry-picks a revision onto another branch, creating a new change.
func (s *ChangesService) CherryPick(ctx context.Context, id, rev string, input CherryPickInput) (*ChangeInfo, error) {
	var out ChangeInfo
	if err := s.client.post(ctx, revPath(id, rev, "cherrypick"), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetActions returns the available actions on a revision.
func (s *ChangesService) GetActions(ctx context.Context, id, rev string) (map[string]ActionInfo, error) {
	var out map[string]ActionInfo
	if err := s.client.get(ctx, revPath(id, rev, "actions"), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListRevisionComments returns the published comments on a revision keyed by
// file path.
func (s *ChangesService) ListRevisionComments(ctx context.Context, id, rev string) (map[string][]CommentInfo, error) {
	return s.revisionComments(ctx, id, rev, "comments")
}

// ListRevisionDrafts returns the caller's draft comments on a revision.
func (s *ChangesService) ListRevisionDrafts(ctx context.Context, id, rev string) (map[string][]CommentInfo, error) {
	return s.revisionComments(ctx, id, rev, "drafts")
}

func (s *ChangesService) revisionComments(ctx context.Context, id, rev, kind string) (map[string][]CommentInfo, error) {
	var out map[string][]CommentInfo
	if err := s.client.get(ctx, revPath(id, rev, kind), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateDraft creates a draft comment on a revision.
func (s *ChangesService) CreateDraft(ctx context.Context, id, rev string, input CommentInput) (*CommentInfo, error) {
	var out CommentInfo
	if err := s.client.put(ctx, revPath(id, rev, "drafts"), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDraft deletes a draft comment by id.
func (s *ChangesService) DeleteDraft(ctx context.Context, id, rev, draftID string) error {
	return s.client.delete(ctx, revPath(id, rev, "drafts/"+encodeID(draftID)), nil)
}

// GetRevisionDescription returns the description of a revision.
func (s *ChangesService) GetRevisionDescription(ctx context.Context, id, rev string) (string, error) {
	var out string
	if err := s.client.get(ctx, revPath(id, rev, "description"), nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// SetRevisionDescription sets the description of a revision.
func (s *ChangesService) SetRevisionDescription(ctx context.Context, id, rev, description string) (string, error) {
	var out string
	if err := s.client.put(ctx, revPath(id, rev, "description"), map[string]string{"description": description}, &out); err != nil {
		return "", err
	}
	return out, nil
}
