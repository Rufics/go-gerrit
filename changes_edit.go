package gerrit

import (
	"bytes"
	"context"
	"net/http"
)

// changeEditInput is the body for restore/rename operations on a change edit.
type changeEditInput struct {
	RestorePath string `json:"restore_path,omitempty"`
	OldPath     string `json:"old_path,omitempty"`
	NewPath     string `json:"new_path,omitempty"`
}

// PublishEditInput controls notifications when publishing a change edit.
type PublishEditInput struct {
	Notify string `json:"notify,omitempty"`
}

// GetEdit returns the current change edit, or nil if none exists (HTTP 204).
func (s *ChangesService) GetEdit(ctx context.Context, id string) (*EditInfo, error) {
	raw, _, status, err := s.client.callBytes(ctx, http.MethodGet, "changes/"+encodeID(id)+"/edit", nil, nil, &callConfig{})
	if err != nil {
		return nil, err
	}
	if status == http.StatusNoContent || len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	var out EditInfo
	if err := decodeJSON(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutEditFile creates or overwrites a file in the change edit with raw content.
func (s *ChangesService) PutEditFile(ctx context.Context, id, file string, content []byte) error {
	return s.client.putRaw(ctx, "changes/"+encodeID(id)+"/edit/"+encodeID(file), content, "application/octet-stream", nil)
}

// GetEditFileContent returns the (base64-decoded) content of a file in the
// change edit.
func (s *ChangesService) GetEditFileContent(ctx context.Context, id, file string) ([]byte, error) {
	return s.client.getContent(ctx, "changes/"+encodeID(id)+"/edit/"+encodeID(file), nil)
}

// DeleteEditFile deletes a file from the change edit.
func (s *ChangesService) DeleteEditFile(ctx context.Context, id, file string) error {
	return s.client.delete(ctx, "changes/"+encodeID(id)+"/edit/"+encodeID(file), nil)
}

// RestoreEditFile restores a file in the change edit to its base content.
func (s *ChangesService) RestoreEditFile(ctx context.Context, id, path string) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/edit", changeEditInput{RestorePath: path}, nil)
}

// RenameEditFile renames a file within the change edit.
func (s *ChangesService) RenameEditFile(ctx context.Context, id, oldPath, newPath string) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/edit", changeEditInput{OldPath: oldPath, NewPath: newPath}, nil)
}

// SetEditMessage sets the commit message of the change edit.
func (s *ChangesService) SetEditMessage(ctx context.Context, id, message string) error {
	return s.client.put(ctx, "changes/"+encodeID(id)+"/edit:message", map[string]string{"message": message}, nil)
}

// GetEditMessage returns the commit message of the change edit.
func (s *ChangesService) GetEditMessage(ctx context.Context, id string) (string, error) {
	content, err := s.client.getContent(ctx, "changes/"+encodeID(id)+"/edit:message", nil)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// PublishEdit publishes the change edit as a new patch set.
func (s *ChangesService) PublishEdit(ctx context.Context, id string, input PublishEditInput) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/edit:publish", input, nil)
}

// RebaseEdit rebases the change edit on the current patch set.
func (s *ChangesService) RebaseEdit(ctx context.Context, id string) error {
	return s.client.post(ctx, "changes/"+encodeID(id)+"/edit:rebase", struct{}{}, nil)
}

// DeleteEdit discards the change edit.
func (s *ChangesService) DeleteEdit(ctx context.Context, id string) error {
	return s.client.delete(ctx, "changes/"+encodeID(id)+"/edit", nil)
}
