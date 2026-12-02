package cms

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
)

var errInvalidLayout = errors.New("invalid layout")

// Check layout that content exists
func layoutValid(raw json.RawMessage) bool {
	var doc struct {
		Content []json.RawMessage `json:"content"`
	}
	return json.Unmarshal(raw, &doc) == nil && doc.Content != nil
}

// If LAYOUT_PATH is missing, copy public/layout.json there (or use that file if the copy fails).
func seedLayout(path, baked string) string {
	if _, err := os.Stat(path); err == nil {
		return path
	}
	data, err := os.ReadFile(baked)
	if err != nil {
		return path
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return baked
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return baked
	}
	return path
}

// Read layout.json off disk. Missing file, bad JSON, or a good file each get their own status.
func readLayout(path string) (int, any) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return http.StatusNotFound, map[string]string{"error": "No layout saved yet"}
		}
		return http.StatusInternalServerError, map[string]string{"error": "Could not read layout"}
	}

	var raw json.RawMessage
	if json.Unmarshal(data, &raw) != nil || !layoutValid(raw) {
		return http.StatusInternalServerError, map[string]string{"error": "Invalid layout on disk"}
	}

	var body any
	_ = json.Unmarshal(raw, &body)
	return http.StatusOK, body
}

func saveLayout(path string, raw json.RawMessage) error {
	if !layoutValid(raw) {
		return errInvalidLayout
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var pretty any
	if err := json.Unmarshal(raw, &pretty); err != nil {
		return err
	}
	out, err := json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}
