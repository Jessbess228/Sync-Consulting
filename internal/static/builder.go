package static

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const prefix = "/website-builder/"

// Serve the built editor at /website-builder/. If the path isn't a real file,
// give them index.html so the editor's own routing still works.
func Mount(router *http.ServeMux, distDir string) {
	files := http.FileServer(http.Dir(distDir))
	router.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, prefix)
		if name == "" {
			name = "index.html"
		}
		name = filepath.Clean(name)
		if strings.HasPrefix(name, "..") {
			http.NotFound(w, r)
			return
		}
		if _, err := os.Stat(filepath.Join(distDir, name)); err != nil {
			name = "index.html"
		}
		// FileServer 301s /index.html to "./" which loops on /website-builder/.
		if name == "index.html" {
			http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
			return
		}
		r.URL.Path = "/" + name
		files.ServeHTTP(w, r)
	})
}
