package api

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// webHandler serves the built single-page app. Unknown paths get
// index.html, so client-side routes work on reload.
func (s *Server) webHandler() http.Handler {
	if s.Web == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "The web UI was not built into this binary. Run `npm run build` in web/ "+
				"and copy web/build to server/internal/web/dist, or use the Docker image.", http.StatusNotFound)
		})
	}
	files := http.FileServerFS(s.Web)
	index, indexErr := fs.ReadFile(s.Web, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")

		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p != "" && p != "index.html" {
			if st, err := fs.Stat(s.Web, p); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "_app/immutable/") {
					h.Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		// A missing build asset is a 404, not the app shell: a stale tab
		// asking for a script from an older build must not get HTML.
		if strings.HasPrefix(p, "_app/") {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		if indexErr != nil {
			http.Error(w, "index.html missing from web build", http.StatusInternalServerError)
			return
		}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	})
}
