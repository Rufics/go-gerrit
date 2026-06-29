package gerrit

// WebLinkInfo is a web link attached to a branch, tag, commit or change.
type WebLinkInfo struct {
	Name     string `json:"name,omitempty"`
	URL      string `json:"url,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
	Tooltip  string `json:"tooltip,omitempty"`
}

// GitPersonInfo identifies the author/committer/tagger of an object.
type GitPersonInfo struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	Date  string `json:"date,omitempty"`
	TZ    int    `json:"tz,omitempty"`
}

// CommitInfo describes a git commit.
type CommitInfo struct {
	Commit    string         `json:"commit,omitempty"`
	Parents   []CommitInfo   `json:"parents,omitempty"`
	Author    *GitPersonInfo `json:"author,omitempty"`
	Committer *GitPersonInfo `json:"committer,omitempty"`
	Subject   string         `json:"subject,omitempty"`
	Message   string         `json:"message,omitempty"`
	WebLinks  []WebLinkInfo  `json:"web_links,omitempty"`
}

// ReflogEntryInfo is one entry of a branch reflog.
type ReflogEntryInfo struct {
	OldID   string         `json:"old_id,omitempty"`
	NewID   string         `json:"new_id,omitempty"`
	Who     *GitPersonInfo `json:"who,omitempty"`
	Comment string         `json:"comment,omitempty"`
}
