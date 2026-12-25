package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// spa serves the built web interface. The interface routes with the URL
// fragment, so only real files and the index page are needed.
func (s *Server) spa() http.Handler {
	files := http.FileServerFS(s.web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if info, err := fs.Stat(s.web, name); err != nil || info.IsDir() {
			if name == "index.html" {
				http.Error(w, "The web interface was not built. Run npm run build in web/ first.", http.StatusNotFound)
				return
			}
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(name, "assets/") {
			// File names contain a content hash.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
