package gerrit

// ChangeInfo describes a Gerrit change. Which fields are populated depends on
// the requested o= options (e.g. CURRENT_REVISION, DETAILED_LABELS, MESSAGES).
type ChangeInfo struct {
	ID                     string                      `json:"id"`
	Project                string                      `json:"project"`
	Branch                 string                      `json:"branch"`
	Topic                  string                      `json:"topic,omitempty"`
	AttentionSet           map[string]AttentionSetInfo `json:"attention_set,omitempty"`
	Assignee               *AccountInfo                `json:"assignee,omitempty"`
	Hashtags               []string                    `json:"hashtags,omitempty"`
	ChangeID               string                      `json:"change_id"`
	Subject                string                      `json:"subject"`
	Status                 string                      `json:"status"`
	Created                string                      `json:"created,omitempty"`
	Updated                string                      `json:"updated,omitempty"`
	Submitted              string                      `json:"submitted,omitempty"`
	Submitter              *AccountInfo                `json:"submitter,omitempty"`
	Starred                bool                        `json:"starred,omitempty"`
	Reviewed               bool                        `json:"reviewed,omitempty"`
	SubmitType             string                      `json:"submit_type,omitempty"`
	Mergeable              bool                        `json:"mergeable,omitempty"`
	Submittable            bool                        `json:"submittable,omitempty"`
	Insertions             int                         `json:"insertions,omitempty"`
	Deletions              int                         `json:"deletions,omitempty"`
	TotalCommentCount      int                         `json:"total_comment_count,omitempty"`
	UnresolvedCommentCount int                         `json:"unresolved_comment_count,omitempty"`
	Number                 int                         `json:"_number"`
	Owner                  *AccountInfo                `json:"owner,omitempty"`
	Actions                map[string]ActionInfo       `json:"actions,omitempty"`
	Labels                 map[string]LabelInfo        `json:"labels,omitempty"`
	PermittedLabels        map[string][]string         `json:"permitted_labels,omitempty"`
	RemovableReviewers     []AccountInfo               `json:"removable_reviewers,omitempty"`
	Reviewers              map[string][]AccountInfo    `json:"reviewers,omitempty"`
	Messages               []ChangeMessageInfo         `json:"messages,omitempty"`
	CurrentRevision        string                      `json:"current_revision,omitempty"`
	Revisions              map[string]RevisionInfo     `json:"revisions,omitempty"`
	WorkInProgress         bool                        `json:"work_in_progress,omitempty"`
	HasReviewStarted       bool                        `json:"has_review_started,omitempty"`
	RevertOf               int                         `json:"revert_of,omitempty"`
	SubmissionID           string                      `json:"submission_id,omitempty"`
	SubmitRecords          []SubmitRecordInfo          `json:"submit_records,omitempty"`
	MoreChanges            bool                        `json:"_more_changes,omitempty"`
}

// AttentionSetInfo is an entry of a change's attention set.
type AttentionSetInfo struct {
	Account    *AccountInfo `json:"account,omitempty"`
	LastUpdate string       `json:"last_update,omitempty"`
	Reason     string       `json:"reason,omitempty"`
}

// ActionInfo describes an available REST action on a change/revision.
type ActionInfo struct {
	Method  string `json:"method,omitempty"`
	Label   string `json:"label,omitempty"`
	Title   string `json:"title,omitempty"`
	Enabled bool   `json:"enabled,omitempty"`
}

// LabelInfo summarises the votes on a review label.
type LabelInfo struct {
	Optional     bool              `json:"optional,omitempty"`
	Approved     *AccountInfo      `json:"approved,omitempty"`
	Rejected     *AccountInfo      `json:"rejected,omitempty"`
	Recommended  *AccountInfo      `json:"recommended,omitempty"`
	Disliked     *AccountInfo      `json:"disliked,omitempty"`
	Blocking     bool              `json:"blocking,omitempty"`
	Value        int               `json:"value,omitempty"`
	DefaultValue int               `json:"default_value,omitempty"`
	All          []ApprovalInfo    `json:"all,omitempty"`
	Values       map[string]string `json:"values,omitempty"`
}

// ApprovalInfo is a single vote by an account on a label.
type ApprovalInfo struct {
	AccountInfo
	Value                int              `json:"value,omitempty"`
	PermittedVotingRange *VotingRangeInfo `json:"permitted_voting_range,omitempty"`
	Date                 string           `json:"date,omitempty"`
	Tag                  string           `json:"tag,omitempty"`
	PostSubmit           bool             `json:"post_submit,omitempty"`
}

// VotingRangeInfo is the inclusive range a user may vote in.
type VotingRangeInfo struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// SubmitRecordInfo describes the submit rule evaluation for a change.
type SubmitRecordInfo struct {
	Status       string                  `json:"status,omitempty"`
	Labels       []SubmitRecordLabelInfo `json:"labels,omitempty"`
	RuleName     string                  `json:"rule_name,omitempty"`
	ErrorMessage string                  `json:"error_message,omitempty"`
}

// SubmitRecordLabelInfo is a label entry within a SubmitRecordInfo.
type SubmitRecordLabelInfo struct {
	Label     string       `json:"label,omitempty"`
	Status    string       `json:"status,omitempty"`
	AppliedBy *AccountInfo `json:"applied_by,omitempty"`
}

// ChangeMessageInfo is a message posted on a change.
type ChangeMessageInfo struct {
	ID             string       `json:"id"`
	Author         *AccountInfo `json:"author,omitempty"`
	RealAuthor     *AccountInfo `json:"real_author,omitempty"`
	Date           string       `json:"date,omitempty"`
	Message        string       `json:"message,omitempty"`
	Tag            string       `json:"tag,omitempty"`
	RevisionNumber int          `json:"_revision_number,omitempty"`
}

// RevisionInfo describes a patch set (revision) of a change.
type RevisionInfo struct {
	Kind        string                `json:"kind,omitempty"`
	Number      int                   `json:"_number"`
	Created     string                `json:"created,omitempty"`
	Uploader    *AccountInfo          `json:"uploader,omitempty"`
	Ref         string                `json:"ref,omitempty"`
	Fetch       map[string]FetchInfo  `json:"fetch,omitempty"`
	Commit      *CommitInfo           `json:"commit,omitempty"`
	Files       map[string]FileInfo   `json:"files,omitempty"`
	Actions     map[string]ActionInfo `json:"actions,omitempty"`
	Reviewed    bool                  `json:"reviewed,omitempty"`
	Description string                `json:"description,omitempty"`
	Draft       bool                  `json:"draft,omitempty"`
}

// FetchInfo holds the protocol-specific fetch information of a revision.
type FetchInfo struct {
	URL      string            `json:"url,omitempty"`
	Ref      string            `json:"ref,omitempty"`
	Commands map[string]string `json:"commands,omitempty"`
}

// FileInfo describes a file changed in a revision.
type FileInfo struct {
	Status        string `json:"status,omitempty"`
	Binary        bool   `json:"binary,omitempty"`
	OldPath       string `json:"old_path,omitempty"`
	LinesInserted int    `json:"lines_inserted,omitempty"`
	LinesDeleted  int    `json:"lines_deleted,omitempty"`
	SizeDelta     int64  `json:"size_delta,omitempty"`
	Size          int64  `json:"size,omitempty"`
}

// ReviewerInfo is an account in a reviewer/CC role, with current approvals.
type ReviewerInfo struct {
	AccountInfo
	Approvals map[string]string `json:"approvals,omitempty"`
}

// SuggestedReviewerInfo is a reviewer suggestion.
type SuggestedReviewerInfo struct {
	Account *AccountInfo `json:"account,omitempty"`
	Group   *GroupInfo   `json:"group,omitempty"`
	Count   int          `json:"count,omitempty"`
}

// CommentRange is an inline comment's character range.
type CommentRange struct {
	StartLine      int `json:"start_line,omitempty"`
	StartCharacter int `json:"start_character,omitempty"`
	EndLine        int `json:"end_line,omitempty"`
	EndCharacter   int `json:"end_character,omitempty"`
}

// CommentInfo is an inline or file comment.
type CommentInfo struct {
	ID         string        `json:"id,omitempty"`
	Path       string        `json:"path,omitempty"`
	Side       string        `json:"side,omitempty"`
	Parent     int           `json:"parent,omitempty"`
	Line       int           `json:"line,omitempty"`
	Range      *CommentRange `json:"range,omitempty"`
	InReplyTo  string        `json:"in_reply_to,omitempty"`
	Message    string        `json:"message,omitempty"`
	Updated    string        `json:"updated,omitempty"`
	Author     *AccountInfo  `json:"author,omitempty"`
	Tag        string        `json:"tag,omitempty"`
	Unresolved bool          `json:"unresolved,omitempty"`
	PatchSet   int           `json:"patch_set,omitempty"`
	CommitID   string        `json:"commit_id,omitempty"`
}

// MergeableInfo reports whether a revision merges cleanly.
type MergeableInfo struct {
	SubmitType    string   `json:"submit_type,omitempty"`
	Strategy      string   `json:"strategy,omitempty"`
	Mergeable     bool     `json:"mergeable"`
	CommitMerged  bool     `json:"commit_merged,omitempty"`
	ContentMerged bool     `json:"content_merged,omitempty"`
	Conflicts     []string `json:"conflicts,omitempty"`
	MergeableInto []string `json:"mergeable_into,omitempty"`
}

// IncludedInInfo lists branches and tags a change is included in.
type IncludedInInfo struct {
	Branches []string            `json:"branches,omitempty"`
	Tags     []string            `json:"tags,omitempty"`
	External map[string][]string `json:"external,omitempty"`
}

// RelatedChangesInfo lists changes related to a revision.
type RelatedChangesInfo struct {
	Changes []RelatedChangeAndCommitInfo `json:"changes,omitempty"`
}

// RelatedChangeAndCommitInfo is one entry of RelatedChangesInfo.
type RelatedChangeAndCommitInfo struct {
	Project         string      `json:"project,omitempty"`
	ChangeID        string      `json:"change_id,omitempty"`
	Commit          *CommitInfo `json:"commit,omitempty"`
	ChangeNumber    int         `json:"_change_number,omitempty"`
	RevisionNumber  int         `json:"_revision_number,omitempty"`
	CurrentRevision int         `json:"_current_revision_number,omitempty"`
	Status          string      `json:"status,omitempty"`
}

// DiffInfo is the diff of a single file in a revision.
type DiffInfo struct {
	MetaA           *DiffFileMetaInfo `json:"meta_a,omitempty"`
	MetaB           *DiffFileMetaInfo `json:"meta_b,omitempty"`
	ChangeType      string            `json:"change_type,omitempty"`
	IntralineStatus string            `json:"intraline_status,omitempty"`
	DiffHeader      []string          `json:"diff_header,omitempty"`
	Content         []DiffContent     `json:"content,omitempty"`
	Binary          bool              `json:"binary,omitempty"`
}

// DiffFileMetaInfo holds metadata about one side of a diff.
type DiffFileMetaInfo struct {
	Name        string        `json:"name,omitempty"`
	ContentType string        `json:"content_type,omitempty"`
	Lines       int           `json:"lines,omitempty"`
	WebLinks    []WebLinkInfo `json:"web_links,omitempty"`
}

// DiffContent is a block of a file diff.
type DiffContent struct {
	A      []string `json:"a,omitempty"`
	B      []string `json:"b,omitempty"`
	AB     []string `json:"ab,omitempty"`
	Skip   int      `json:"skip,omitempty"`
	Common bool     `json:"common,omitempty"`
}

// EditInfo describes a change edit (an in-progress, unpublished patch set).
type EditInfo struct {
	Commit       CommitInfo           `json:"commit,omitempty"`
	BaseRevision string               `json:"base_revision,omitempty"`
	Ref          string               `json:"ref,omitempty"`
	Fetch        map[string]FetchInfo `json:"fetch,omitempty"`
	Files        map[string]FileInfo  `json:"files,omitempty"`
}

// ── Input types ──────────────────────────────────────────────────────────────

// ChangeInput creates a new change.
type ChangeInput struct {
	Project        string `json:"project"`
	Branch         string `json:"branch"`
	Subject        string `json:"subject"`
	Topic          string `json:"topic,omitempty"`
	Status         string `json:"status,omitempty"`
	BaseChange     string `json:"base_change,omitempty"`
	BaseCommit     string `json:"base_commit,omitempty"`
	NewBranch      bool   `json:"new_branch,omitempty"`
	WorkInProgress bool   `json:"work_in_progress,omitempty"`
}

// ReviewInput is the body of the set-review endpoint: votes, comments, replies,
// reviewer changes and attention-set updates in one request.
type ReviewInput struct {
	Message                          string                    `json:"message,omitempty"`
	Tag                              string                    `json:"tag,omitempty"`
	Labels                           map[string]int            `json:"labels,omitempty"`
	Comments                         map[string][]CommentInput `json:"comments,omitempty"`
	Drafts                           string                    `json:"drafts,omitempty"`
	Notify                           string                    `json:"notify,omitempty"`
	OmitDuplicateComments            bool                      `json:"omit_duplicate_comments,omitempty"`
	OnBehalfOf                       string                    `json:"on_behalf_of,omitempty"`
	Reviewers                        []ReviewerInput           `json:"reviewers,omitempty"`
	Ready                            bool                      `json:"ready,omitempty"`
	WorkInProgress                   bool                      `json:"work_in_progress,omitempty"`
	AddToAttentionSet                []AttentionSetInput       `json:"add_to_attention_set,omitempty"`
	RemoveFromAttentionSet           []AttentionSetInput       `json:"remove_from_attention_set,omitempty"`
	IgnoreAutomaticAttentionSetRules bool                      `json:"ignore_automatic_attention_set_rules,omitempty"`
}

// CommentInput adds or updates a comment via ReviewInput or the drafts API.
type CommentInput struct {
	ID         string        `json:"id,omitempty"`
	Path       string        `json:"path,omitempty"`
	Side       string        `json:"side,omitempty"`
	Line       int           `json:"line,omitempty"`
	Range      *CommentRange `json:"range,omitempty"`
	InReplyTo  string        `json:"in_reply_to,omitempty"`
	Updated    string        `json:"updated,omitempty"`
	Message    string        `json:"message,omitempty"`
	Unresolved *bool         `json:"unresolved,omitempty"`
}

// ReviewerInput adds a reviewer or CC.
type ReviewerInput struct {
	Reviewer  string `json:"reviewer"`
	State     string `json:"state,omitempty"` // REVIEWER or CC
	Confirmed bool   `json:"confirmed,omitempty"`
	Notify    string `json:"notify,omitempty"`
}

// AttentionSetInput adds or removes a user from the attention set.
type AttentionSetInput struct {
	User   string `json:"user,omitempty"`
	Reason string `json:"reason"`
	Notify string `json:"notify,omitempty"`
}

// ReviewResult is returned by the set-review endpoint.
type ReviewResult struct {
	Labels    map[string]int               `json:"labels,omitempty"`
	Reviewers map[string]AddReviewerResult `json:"reviewers,omitempty"`
	Ready     bool                         `json:"ready,omitempty"`
	Error     string                       `json:"error,omitempty"`
}

// AddReviewerResult is the outcome of adding a reviewer.
type AddReviewerResult struct {
	Input     string         `json:"input,omitempty"`
	Reviewers []ReviewerInfo `json:"reviewers,omitempty"`
	CCs       []ReviewerInfo `json:"ccs,omitempty"`
	Error     string         `json:"error,omitempty"`
	Confirm   bool           `json:"confirm,omitempty"`
}

// AbandonInput is the body for abandoning a change.
type AbandonInput struct {
	Message string `json:"message,omitempty"`
	Notify  string `json:"notify,omitempty"`
}

// RestoreInput is the body for restoring a change.
type RestoreInput struct {
	Message string `json:"message,omitempty"`
}

// MoveInput is the body for moving a change to another branch.
type MoveInput struct {
	DestinationBranch string `json:"destination_branch"`
	Message           string `json:"message,omitempty"`
}

// RebaseInput is the body for rebasing a change/revision.
type RebaseInput struct {
	Base           string `json:"base,omitempty"`
	AllowConflicts bool   `json:"allow_conflicts,omitempty"`
}

// RevertInput is the body for reverting a change.
type RevertInput struct {
	Message string `json:"message,omitempty"`
	Notify  string `json:"notify,omitempty"`
	Topic   string `json:"topic,omitempty"`
}

// SubmitInput is the body for submitting a change.
type SubmitInput struct {
	OnBehalfOf string `json:"on_behalf_of,omitempty"`
	Notify     string `json:"notify,omitempty"`
}

// CherryPickInput is the body for cherry-picking a revision.
type CherryPickInput struct {
	Message        string `json:"message,omitempty"`
	Destination    string `json:"destination"`
	Base           string `json:"base,omitempty"`
	Parent         int    `json:"parent,omitempty"`
	AllowConflicts bool   `json:"allow_conflicts,omitempty"`
	KeepReviewers  bool   `json:"keep_reviewers,omitempty"`
}

// TopicInput sets a change topic.
type TopicInput struct {
	Topic string `json:"topic,omitempty"`
}

// HashtagsInput adds and/or removes hashtags.
type HashtagsInput struct {
	Add    []string `json:"add,omitempty"`
	Remove []string `json:"remove,omitempty"`
}
