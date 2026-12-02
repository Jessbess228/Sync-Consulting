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

// Read layout.json off disk. the cases of a Missing file, bad JSON, or a good file each get
// their own status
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
