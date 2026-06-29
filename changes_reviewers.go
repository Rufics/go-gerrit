package gerrit

import (
	"context"
	"net/url"
	"strconv"
)

// DeleteReviewerInput controls notifications when removing a reviewer.
type DeleteReviewerInput struct {
	Notify string `json:"notify,omitempty"`
}

// DeleteVoteInput controls notifications when removing a vote.
type DeleteVoteInput struct {
	Notify string `json:"notify,omitempty"`
}

// ListReviewers returns the reviewers of a change.
func (s *ChangesService) ListReviewers(ctx context.Context, id string) ([]ReviewerInfo, error) {
	var out []ReviewerInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/reviewers/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetReviewer returns a single reviewer of a change (a group reviewer may
// resolve to several accounts).
func (s *ChangesService) GetReviewer(ctx context.Context, id, reviewer string) ([]ReviewerInfo, error) {
	var out []ReviewerInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/reviewers/"+encodeID(reviewer), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddReviewer adds a reviewer or CC to a change.
func (s *ChangesService) AddReviewer(ctx context.Context, id string, input ReviewerInput) (*AddReviewerResult, error) {
	var out AddReviewerResult
	if err := s.client.post(ctx, "changes/"+encodeID(id)+"/reviewers", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteReviewer removes a reviewer (and their votes) from a change.
func (s *ChangesService) DeleteReviewer(ctx context.Context, id, reviewer string, input DeleteReviewerInput) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/reviewers/"+encodeID(reviewer)+"/delete", input, nil)
}

// ListVotes returns the votes of a reviewer on a change, keyed by label.
func (s *ChangesService) ListVotes(ctx context.Context, id, reviewer string) (map[string]int, error) {
	var out map[string]int
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/reviewers/"+encodeID(reviewer)+"/votes/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteVote removes a single label vote of a reviewer.
func (s *ChangesService) DeleteVote(ctx context.Context, id, reviewer, label string, input DeleteVoteInput) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/reviewers/"+encodeID(reviewer)+"/votes/"+encodeID(label)+"/delete", input, nil)
}

// SuggestReviewers suggests reviewers for a change. n limits the number of
// suggestions (0 uses the server default).
func (s *ChangesService) SuggestReviewers(ctx context.Context, id, query string, n int) ([]SuggestedReviewerInfo, error) {
	q := url.Values{}
	if query != "" {
		q.Set("q", query)
	}
	if n > 0 {
		q.Set("n", strconv.Itoa(n))
	}
	var out []SuggestedReviewerInfo
	if err := s.client.get(ctx, "changes/"+encodeID(id)+"/suggest_reviewers", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}
