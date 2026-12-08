// Package api implements the DevsConnect HTTP API with the same routes,
// payloads and status codes as the Express implementation.
package api

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"devsconnect/internal/store"
)

// API holds the dependencies of the HTTP handlers.
type API struct {
	store       *store.Store
	secret      []byte
	uploadsDir  string
	frontendDir string
	logger      *slog.Logger
}

func New(st *store.Store, secret, uploadsDir, frontendDir string, logger *slog.Logger) *API {
	return &API{
		store:       st,
		secret:      []byte(secret),
		uploadsDir:  uploadsDir,
		frontendDir: frontendDir,
		logger:      logger,
	}
}

// Handler returns the root handler with Express-compatible routing and CORS.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()

	// Route names are lower-case because Express matches paths
	// case-insensitively (the bundled frontend calls /posts/addlike).
	mux.HandleFunc("POST /api/v1/user/register", a.register)
	mux.HandleFunc("GET /api/v1/user/login", a.login)
	mux.HandleFunc("GET /api/v1/user/userauth", a.userAuth)

	mux.HandleFunc("POST /api/v1/posts/createpost", a.createPost)
	mux.HandleFunc("GET /api/v1/posts/getposts", a.getPosts)
	mux.HandleFunc("GET /api/v1/posts/getpost/{id}", a.getPost)
	mux.HandleFunc("DELETE /api/v1/posts/deletepost/{id}", a.deletePost)
	mux.HandleFunc("PUT /api/v1/posts/addlike", a.addLike)
	mux.HandleFunc("PUT /api/v1/posts/removelike", a.removeLike)
	mux.HandleFunc("GET /api/v1/posts/getfilteredposts", a.getFilteredPosts)

	mux.HandleFunc("POST /api/v1/posts/contributionrequests/createrequest", a.createContributionRequest)
	mux.HandleFunc("PUT /api/v1/posts/contributionrequests/updatestatus", a.updateContributionStatus)
	mux.HandleFunc("GET /api/v1/posts/contributionrequests/getrequests", a.getContributionRequests)
	mux.HandleFunc("GET /api/v1/posts/contributionrequests/getmyrequests", a.getMyContributionRequests)
	mux.HandleFunc("PUT /api/v1/posts/contributionrequests/updaterating", a.updateContributionRating)

	mux.HandleFunc("GET /api/v1/{userId}/discuss/getchatrooms", a.getChatRooms)
	mux.HandleFunc("POST /api/v1/{userId}/discuss/sendmessage", a.sendMessage)
	mux.HandleFunc("GET /api/v1/{userId}/discuss/getmessages/{id}", a.getMessages)

	mux.HandleFunc("/", a.static)

	return withCORS(normalizeAPIPath(mux))
}

// normalizeAPIPath reproduces Express' default routing behaviour for API
// routes: case-insensitive matching and tolerance for trailing slashes.
// Static file paths keep their original case.
func normalizeAPIPath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lower := strings.ToLower(r.URL.Path)
		if strings.HasPrefix(lower, "/api/") {
			path := strings.TrimRight(lower, "/")
			if path == "" {
				path = "/"
			}
			if path != r.URL.Path {
				r = r.Clone(r.Context())
				r.URL.Path = path
				r.URL.RawPath = ""
			}
		}
		next.ServeHTTP(w, r)
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Credentials", "true")
		if r.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", "GET,HEAD,PUT,PATCH,POST,DELETE")
			h.Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// static serves uploaded thumbnails and the built frontend, in the same order
// as server.js (uploads directory, src/routes/uploads, frontend/dist).
func (a *API) static(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		expressNotFound(w, r)
		return
	}
	clean := filepath.Clean("/" + r.URL.Path)
	roots := []string{"uploads", a.uploadsDir, a.frontendDir}
	for _, root := range roots {
		if root == "" {
			continue
		}
		target := filepath.Join(root, clean)
		info, err := os.Stat(target)
		if err != nil {
			continue
		}
		if info.IsDir() {
			target = filepath.Join(target, "index.html")
			if _, err := os.Stat(target); err != nil {
				continue
			}
		}
		w.Header().Set("Cache-Control", "public, max-age=0")
		http.ServeFile(w, r, target)
		return
	}
	expressNotFound(w, r)
}

// expressNotFound writes the HTML 404 page the Express finalhandler produces.
func expressNotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n" +
		"<title>Error</title>\n</head>\n<body>\n<pre>Cannot " + r.Method + " " +
		htmlEscapePath(r.URL.Path) + "</pre>\n</body>\n</html>\n"))
}

func htmlEscapePath(p string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&#39;")
	return r.Replace(p)
}
