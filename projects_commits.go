package gerrit

import (
	"context"
	"net/url"
)

// GetCommit returns information about a commit in a project.
func (s *ProjectsService) GetCommit(ctx context.Context, project, commit string) (*CommitInfo, error) {
	var out CommitInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/commits/"+encodeID(commit), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCommitContent returns the (base64-decoded) content of a file at a commit.
func (s *ProjectsService) GetCommitContent(ctx context.Context, project, commit, file string) ([]byte, error) {
	return s.client.getContent(ctx, "projects/"+encodeID(project)+"/commits/"+encodeID(commit)+"/files/"+encodeID(file)+"/content", nil)
}

// ListChildProjects returns the direct (or, when recursive, transitive) child
// projects of a project.
func (s *ProjectsService) ListChildProjects(ctx context.Context, project string, recursive bool) ([]ProjectInfo, error) {
	q := url.Values{}
	boolFlag(q, "recursive", recursive)
	var out []ProjectInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/children/", q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetChildProject returns a single child project.
func (s *ProjectsService) GetChildProject(ctx context.Context, project, child string) (*ProjectInfo, error) {
	var out ProjectInfo
	if err := s.client.get(ctx, "projects/"+encodeID(project)+"/children/"+encodeID(child), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
