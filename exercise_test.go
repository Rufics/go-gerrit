package gerrit

import (
	"context"
	"net/http"
	"testing"
)

// exerciser drives every resource-service method against a mock server and
// asserts that the error each call returns matches the expectation for that
// server: the success server must yield no error, and the failing server must
// yield one. This both exercises the wrapper methods (for coverage) and checks
// that each correctly propagates success and failure.
type exerciser struct {
	t       *testing.T
	wantErr bool
}

// errOf returns the error from a (value, error) result, discarding the value
// the exercise test does not need. The error itself is always asserted by check.
func errOf[T any](_ T, err error) error { return err }

// check asserts an error matches the exerciser's expectation.
func (x *exerciser) check(err error) {
	x.t.Helper()
	switch {
	case x.wantErr && err == nil:
		x.t.Error("expected an error, got nil")
	case !x.wantErr && err != nil:
		x.t.Errorf("unexpected error: %v", err)
	}
}

func TestExerciseAllMethods(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr bool
	}{
		{
			name:    "success",
			handler: func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) },
			wantErr: false,
		},
		{
			name:    "server_error",
			handler: func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", http.StatusInternalServerError) },
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := makeServer(t, tc.handler)
			c := newClient(t, srv)
			x := &exerciser{t: t, wantErr: tc.wantErr}
			x.all(context.Background(), c)
		})
	}
}

func (x *exerciser) all(ctx context.Context, c *Client) {
	x.access(ctx, c)
	x.accounts(ctx, c)
	x.changes(ctx, c)
	x.config(ctx, c)
	x.groups(ctx, c)
	x.plugins(ctx, c)
	x.projects(ctx, c)
	x.check(errOf(c.Documentation().Search(ctx, "query")))
}

func (x *exerciser) access(ctx context.Context, c *Client) {
	x.check(errOf(c.Access().ListRights(ctx, "All-Projects", "p2")))
}

func (x *exerciser) accounts(ctx context.Context, c *Client) {
	s := c.Accounts()
	x.check(errOf(s.Get(ctx, "self")))
	x.check(errOf(s.GetDetail(ctx, "self")))
	x.check(errOf(s.Query(ctx, "is:active", ListOptions{Limit: 10, Options: []string{"DETAILS"}})))
	x.check(errOf(s.QueryAll(ctx, "is:active", "DETAILS")))
	x.check(errOf(s.Create(ctx, "newuser", AccountInput{Name: "N"})))
	x.check(errOf(s.GetCapabilities(ctx, "viewAccess", "x")))
	x.check(errOf(s.HasCapability(ctx, "viewAccess")))
	x.check(errOf(s.ListGroups(ctx, "1000")))
	x.check(s.Index(ctx, "1000"))

	x.check(errOf(s.GetName(ctx, "self")))
	x.check(errOf(s.SetName(ctx, "self", "N")))
	x.check(s.DeleteName(ctx, "self"))
	x.check(errOf(s.GetUsername(ctx, "self")))
	x.check(errOf(s.SetUsername(ctx, "self", "u")))
	x.check(errOf(s.IsActive(ctx, "self")))
	x.check(s.SetActive(ctx, "self"))
	x.check(s.DeleteActive(ctx, "self"))
	x.check(errOf(s.GetStatus(ctx, "self")))
	x.check(errOf(s.SetStatus(ctx, "self", "busy")))
	x.check(errOf(s.SetDisplayName(ctx, "self", "D")))
	x.check(errOf(s.SetHTTPPassword(ctx, "self", HTTPPasswordInput{GenerateNew: true})))
	x.check(s.DeleteHTTPPassword(ctx, "self"))
	x.check(errOf(s.GetOAuthToken(ctx, "self")))
	x.check(errOf(s.ListExternalIDs(ctx, "self")))
	x.check(s.DeleteExternalIDs(ctx, "self", "mailto:x"))

	x.check(errOf(s.ListEmails(ctx, "self")))
	x.check(errOf(s.GetEmail(ctx, "self", "a@b")))
	x.check(errOf(s.CreateEmail(ctx, "self", "a@b", EmailInput{Preferred: true})))
	x.check(s.DeleteEmail(ctx, "self", "a@b"))
	x.check(s.SetPreferredEmail(ctx, "self", "a@b"))
	x.check(errOf(s.ListSSHKeys(ctx, "self")))
	x.check(errOf(s.GetSSHKey(ctx, "self", 1)))
	x.check(errOf(s.AddSSHKey(ctx, "self", "ssh-rsa AAAA")))
	x.check(s.DeleteSSHKey(ctx, "self", 1))
	x.check(errOf(s.ListGPGKeys(ctx, "self")))
	x.check(errOf(s.GetGPGKey(ctx, "self", "0xABCD")))
	x.check(errOf(s.AddGPGKeys(ctx, "self", GpgKeysInput{Add: []string{"k"}})))
	x.check(s.DeleteGPGKey(ctx, "self", "0xABCD"))

	x.check(errOf(s.GetPreferences(ctx, "self")))
	x.check(errOf(s.SetPreferences(ctx, "self", map[string]any{"k": "v"})))
	x.check(errOf(s.GetDiffPreferences(ctx, "self")))
	x.check(errOf(s.SetDiffPreferences(ctx, "self", map[string]any{})))
	x.check(errOf(s.GetEditPreferences(ctx, "self")))
	x.check(errOf(s.SetEditPreferences(ctx, "self", map[string]any{})))
	x.check(errOf(s.GetWatchedProjects(ctx, "self")))
	x.check(errOf(s.AddWatchedProjects(ctx, "self", []ProjectWatchInfo{{Project: "p"}})))
	x.check(s.DeleteWatchedProjects(ctx, "self", []ProjectWatchInfo{{Project: "p"}}))
}

func (x *exerciser) changes(ctx context.Context, c *Client) {
	ch := c.Changes()
	x.check(errOf(ch.Query(ctx, ChangeQueryOptions{Query: "status:open", Limit: 5, Options: []string{"LABELS"}})))
	x.check(errOf(ch.QueryAll(ctx, "status:open", "LABELS")))
	x.check(errOf(ch.Get(ctx, "1", "LABELS")))
	x.check(errOf(ch.GetDetail(ctx, "1", "LABELS")))
	x.check(errOf(ch.Create(ctx, ChangeInput{Project: "p", Branch: "main", Subject: "s"})))
	x.check(ch.Delete(ctx, "1"))
	x.check(errOf(ch.GetTopic(ctx, "1")))
	x.check(errOf(ch.SetTopic(ctx, "1", "t")))
	x.check(ch.DeleteTopic(ctx, "1"))
	x.check(errOf(ch.GetHashtags(ctx, "1")))
	x.check(errOf(ch.SetHashtags(ctx, "1", HashtagsInput{Add: []string{"h"}})))
	x.check(errOf(ch.Abandon(ctx, "1", AbandonInput{})))
	x.check(errOf(ch.Restore(ctx, "1", RestoreInput{})))
	x.check(errOf(ch.Move(ctx, "1", MoveInput{DestinationBranch: "x"})))
	x.check(errOf(ch.Rebase(ctx, "1", RebaseInput{})))
	x.check(errOf(ch.Revert(ctx, "1", RevertInput{})))
	x.check(errOf(ch.Submit(ctx, "1", SubmitInput{})))
	x.check(errOf(ch.SubmittedTogether(ctx, "1")))
	x.check(errOf(ch.ListMessages(ctx, "1")))
	x.check(errOf(ch.GetIncludedIn(ctx, "1")))
	x.check(errOf(ch.ListComments(ctx, "1")))
	x.check(errOf(ch.ListRobotComments(ctx, "1")))
	x.check(errOf(ch.ListDrafts(ctx, "1")))
	x.check(errOf(ch.GetAttentionSet(ctx, "1")))
	x.check(errOf(ch.AddToAttentionSet(ctx, "1", AttentionSetInput{Reason: "r"})))
	x.check(ch.RemoveFromAttentionSet(ctx, "1", "u", AttentionSetInput{Reason: "r"}))
	x.check(ch.Index(ctx, "1"))
	x.check(errOf(ch.Check(ctx, "1")))

	x.check(errOf(ch.ListReviewers(ctx, "1")))
	x.check(errOf(ch.GetReviewer(ctx, "1", "u")))
	x.check(errOf(ch.AddReviewer(ctx, "1", ReviewerInput{Reviewer: "u"})))
	x.check(ch.DeleteReviewer(ctx, "1", "u", DeleteReviewerInput{}))
	x.check(errOf(ch.ListVotes(ctx, "1", "u")))
	x.check(ch.DeleteVote(ctx, "1", "u", "Code-Review", DeleteVoteInput{}))
	x.check(errOf(ch.SuggestReviewers(ctx, "1", "q", 5)))

	x.check(errOf(ch.SetReview(ctx, "1", "current", ReviewInput{Labels: map[string]int{"Code-Review": 2}})))
	x.check(errOf(ch.GetReview(ctx, "1", "current")))
	x.check(errOf(ch.ListFiles(ctx, "1", "current", FileListOptions{Base: "2", Parent: 1, Reviewed: true, Query: "x"})))
	x.check(errOf(ch.GetContent(ctx, "1", "current", "f.go")))
	x.check(errOf(ch.GetDiff(ctx, "1", "current", "f.go")))
	x.check(ch.SetReviewed(ctx, "1", "current", "f.go"))
	x.check(ch.DeleteReviewed(ctx, "1", "current", "f.go"))
	x.check(errOf(ch.GetPatch(ctx, "1", "current", false)))
	x.check(errOf(ch.GetPatch(ctx, "1", "current", true)))
	x.check(errOf(ch.GetCommit(ctx, "1", "current")))
	x.check(errOf(ch.GetMergeable(ctx, "1", "current")))
	x.check(errOf(ch.GetRelatedChanges(ctx, "1", "current")))
	x.check(errOf(ch.GetSubmitType(ctx, "1", "current")))
	x.check(errOf(ch.RebaseRevision(ctx, "1", "current", RebaseInput{})))
	x.check(errOf(ch.CherryPick(ctx, "1", "current", CherryPickInput{Destination: "x"})))
	x.check(errOf(ch.GetActions(ctx, "1", "current")))
	x.check(errOf(ch.ListRevisionComments(ctx, "1", "current")))
	x.check(errOf(ch.ListRevisionDrafts(ctx, "1", "current")))
	x.check(errOf(ch.CreateDraft(ctx, "1", "current", CommentInput{Message: "m"})))
	x.check(ch.DeleteDraft(ctx, "1", "current", "d1"))
	x.check(errOf(ch.GetRevisionDescription(ctx, "1", "current")))
	x.check(errOf(ch.SetRevisionDescription(ctx, "1", "current", "d")))

	x.check(errOf(ch.GetEdit(ctx, "1")))
	x.check(ch.PutEditFile(ctx, "1", "f.go", []byte("x")))
	x.check(errOf(ch.GetEditFileContent(ctx, "1", "f.go")))
	x.check(ch.DeleteEditFile(ctx, "1", "f.go"))
	x.check(ch.RestoreEditFile(ctx, "1", "f.go"))
	x.check(ch.RenameEditFile(ctx, "1", "a", "b"))
	x.check(ch.SetEditMessage(ctx, "1", "m"))
	x.check(errOf(ch.GetEditMessage(ctx, "1")))
	x.check(ch.PublishEdit(ctx, "1", PublishEditInput{}))
	x.check(ch.RebaseEdit(ctx, "1"))
	x.check(ch.DeleteEdit(ctx, "1"))
}

func (x *exerciser) config(ctx context.Context, c *Client) {
	cfg := c.Config()
	x.check(errOf(cfg.GetVersion(ctx)))
	x.check(errOf(cfg.GetServerInfo(ctx)))
	x.check(errOf(cfg.ReloadConfig(ctx)))
	x.check(cfg.ConfirmEmail(ctx, "tok"))
	x.check(errOf(cfg.ListCaches(ctx)))
	x.check(errOf(cfg.GetCache(ctx, "accounts")))
	x.check(cfg.FlushCache(ctx, "accounts"))
	x.check(cfg.CacheOperation(ctx, CacheOperationInput{Operation: "FLUSH_ALL"}))
	x.check(errOf(cfg.GetSummary(ctx, true)))
	x.check(errOf(cfg.ListTasks(ctx)))
	x.check(errOf(cfg.GetTask(ctx, "t1")))
	x.check(cfg.DeleteTask(ctx, "t1"))
	x.check(errOf(cfg.ListTopMenus(ctx)))
	x.check(errOf(cfg.GetDefaultPreferences(ctx)))
	x.check(errOf(cfg.SetDefaultPreferences(ctx, map[string]any{})))
}

func (x *exerciser) groups(ctx context.Context, c *Client) {
	g := c.Groups()
	x.check(errOf(g.Get(ctx, "grp")))
	x.check(errOf(g.GetDetail(ctx, "grp")))
	x.check(errOf(g.Members(ctx, "grp", true)))
	x.check(errOf(g.Create(ctx, "grp", GroupInput{})))
	x.check(g.Ensure(ctx, "grp"))
	x.check(g.Delete(ctx, "grp"))

	x.check(errOf(g.ListMembers(ctx, "grp")))
	x.check(errOf(g.GetMember(ctx, "grp", "1000")))
	x.check(errOf(g.AddMembers(ctx, "grp", "1000")))
	x.check(g.RemoveMembers(ctx, "grp", "1000"))
	x.check(errOf(g.ListSubgroups(ctx, "grp")))
	x.check(errOf(g.AddSubgroups(ctx, "grp", "sub")))
	x.check(g.RemoveSubgroups(ctx, "grp", "sub"))

	x.check(errOf(g.List(ctx, GroupListOptions{Project: "p", User: "u", Owned: true, Substring: "m", Regex: "r", Limit: 10, Start: 5, Options: []string{"MEMBERS"}})))
	x.check(errOf(g.GetName(ctx, "grp")))
	x.check(errOf(g.SetName(ctx, "grp", "n")))
	x.check(errOf(g.GetDescription(ctx, "grp")))
	x.check(errOf(g.SetDescription(ctx, "grp", "d")))
	x.check(g.DeleteDescription(ctx, "grp"))
	x.check(errOf(g.GetOptions(ctx, "grp")))
	x.check(errOf(g.SetOptions(ctx, "grp", GroupOptionsInput{VisibleToAll: true})))
	x.check(errOf(g.GetOwner(ctx, "grp")))
	x.check(errOf(g.SetOwner(ctx, "grp", "o")))
	x.check(errOf(g.GetAuditLog(ctx, "grp")))
	x.check(g.Index(ctx, "grp"))
}

func (x *exerciser) plugins(ctx context.Context, c *Client) {
	p := c.Plugins()
	x.check(errOf(p.List(ctx, true)))
	x.check(errOf(p.GetStatus(ctx, "pl")))
	x.check(errOf(p.Install(ctx, "pl", PluginInput{URL: "u"})))
	x.check(errOf(p.Enable(ctx, "pl")))
	x.check(errOf(p.Disable(ctx, "pl")))
	x.check(errOf(p.Reload(ctx, "pl")))
}

func (x *exerciser) projects(ctx context.Context, c *Client) {
	pr := c.Projects()
	x.check(errOf(pr.List(ctx, ProjectListOptions{Prefix: "a", Substring: "b", Regex: "c", Type: "ALL", Description: true, Branches: []string{"main"}, Tree: true, All: true, State: "ACTIVE", Limit: 10, Start: 5})))
	x.check(errOf(pr.Get(ctx, "p")))
	x.check(errOf(pr.Create(ctx, "p", CreateProjectInput{})))
	x.check(pr.Delete(ctx, "p"))
	x.check(errOf(pr.GetDescription(ctx, "p")))
	x.check(errOf(pr.SetDescription(ctx, "p", "d", "msg")))
	x.check(errOf(pr.GetParent(ctx, "p")))
	x.check(errOf(pr.SetParent(ctx, "p", "par", "msg")))
	x.check(errOf(pr.GetHEAD(ctx, "p")))
	x.check(errOf(pr.SetHEAD(ctx, "p", "refs/heads/main")))
	x.check(pr.Index(ctx, "p", true))

	x.check(errOf(pr.GetAccess(ctx, "p")))
	x.check(errOf(pr.SetAccess(ctx, "p", SetAccessInput{})))
	x.check(errOf(pr.CreateAccessChange(ctx, "p", SetAccessInput{})))
	x.check(errOf(pr.CheckAccess(ctx, "p", "1000", "refs/heads/main", "read")))

	x.check(errOf(pr.ListBranches(ctx, "p", RefListOptions{Limit: 5, Skip: 1, Substring: "m", Regex: "r"})))
	x.check(errOf(pr.GetBranch(ctx, "p", "main")))
	x.check(errOf(pr.CreateBranch(ctx, "p", "main", BranchInput{Revision: "HEAD"})))
	x.check(pr.DeleteBranch(ctx, "p", "main"))
	x.check(pr.DeleteBranches(ctx, "p", "a", "b"))
	x.check(errOf(pr.GetBranchContent(ctx, "p", "main", "f")))
	x.check(errOf(pr.GetReflog(ctx, "p", "main")))

	x.check(errOf(pr.ListTags(ctx, "p", RefListOptions{})))
	x.check(errOf(pr.GetTag(ctx, "p", "v1")))
	x.check(errOf(pr.CreateTag(ctx, "p", "v1", TagInput{})))
	x.check(pr.DeleteTag(ctx, "p", "v1"))
	x.check(pr.DeleteTags(ctx, "p", "v1"))

	x.check(errOf(pr.GetCommit(ctx, "p", "abc")))
	x.check(errOf(pr.GetCommitContent(ctx, "p", "abc", "f")))
	x.check(errOf(pr.ListChildProjects(ctx, "p", true)))
	x.check(errOf(pr.GetChildProject(ctx, "p", "child")))

	x.check(errOf(pr.ListDashboards(ctx, "p")))
	x.check(errOf(pr.GetDashboard(ctx, "p", "default")))
	x.check(errOf(pr.SetDashboard(ctx, "p", "default", DashboardInput{})))
	x.check(pr.DeleteDashboard(ctx, "p", "default"))

	x.check(errOf(pr.ListLabels(ctx, "p")))
	x.check(errOf(pr.GetLabel(ctx, "p", "Code-Review")))
	x.check(errOf(pr.CreateLabel(ctx, "p", "L", LabelDefinitionInput{})))
	x.check(errOf(pr.SetLabel(ctx, "p", "L", LabelDefinitionInput{})))
	x.check(pr.DeleteLabel(ctx, "p", "L"))
	x.check(pr.SetLabels(ctx, "p", BatchLabelInput{}))

	x.check(errOf(pr.ListSubmitRequirements(ctx, "p")))
	x.check(errOf(pr.GetSubmitRequirement(ctx, "p", "R")))
	x.check(errOf(pr.CreateSubmitRequirement(ctx, "p", "R", SubmitRequirementInput{})))
	x.check(errOf(pr.UpdateSubmitRequirement(ctx, "p", "R", SubmitRequirementInput{})))
	x.check(pr.DeleteSubmitRequirement(ctx, "p", "R"))
}
