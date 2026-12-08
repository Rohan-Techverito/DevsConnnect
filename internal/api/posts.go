package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"devsconnect/internal/store"
)

func jsParseInt(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	// parseInt semantics: optional sign and decimal digits, trailing garbage stops parsing.
	end := 0
	if s[0] == '+' || s[0] == '-' {
		end = 1
	}
	digitsStart := end
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == digitsStart {
		return 0, false
	}
	v, err := strconv.Atoi(s[:end])
	if err != nil {
		return 0, false
	}
	return v, true
}

func jsToInt(v any) (int, bool) {
	switch t := v.(type) {
	case float64:
		return int(t), true
	case string:
		return jsParseInt(t)
	case nil:
		return 0, false
	default:
		return jsParseInt(fmt.Sprint(t))
	}
}

func jsToNumberString(v any) (string, bool) {
	switch t := v.(type) {
	case nil:
		return "", false
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10), true
		}
		return strconv.FormatFloat(t, 'f', -1, 64), true
	case string:
		return t, true
	default:
		return fmt.Sprint(t), true
	}
}

func postToJSON(p store.Post) postJSON {
	return postJSON{
		ID:               p.ID,
		Name:             p.Name,
		Description:      p.Description,
		UserID:           p.UserID,
		GitHubLink:       p.GitHubLink,
		DeployedLink:     p.DeployedLink,
		Likes:            nonNil(p.Likes),
		DemoVideoLink:    p.DemoVideoLink,
		ThumbnailImgURL:  p.ThumbnailImgURL,
		TechnologiesUsed: nonNil(p.TechnologiesUsed),
		CreatedAt:        jsTime(p.CreatedAt),
		User:             p.UserName,
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func contributionToJSON(c store.Contribution) contributionJSON {
	return contributionJSON{
		ID:                  c.ID,
		RequesterID:         c.RequesterID,
		PostID:              c.PostID,
		Status:              c.Status,
		InterestDescription: c.InterestDescription,
		Rating:              c.Rating,
		WishesToWorkOn:      c.WishesToWorkOn,
		CreatedAt:           jsTime(c.CreatedAt),
		ChatRoomID:          c.ChatRoomID,
	}
}

func receivedToJSON(c store.ReceivedContribution) receivedContributionJSON {
	return receivedContributionJSON{
		contributionJSON: contributionToJSON(c.Contribution),
		Requester: requesterJSON{
			Name:        c.RequesterName,
			CollegeName: c.RequesterCollege,
			Email:       c.RequesterEmail,
		},
		RequesterName: c.RequesterName,
		CollegeName:   c.RequesterCollege,
		PostName:      c.PostName,
	}
}

// isConnectionError reports whether err means the database went away (transport
// failure, pool failure, or a connection-level SQLSTATE), so the Prisma
// compatible message can be used.
func isConnectionError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// Class 08 = connection exception; 57P01 = admin shutdown,
		// 57P03 = cannot connect now.
		return strings.HasPrefix(pgErr.Code, "08") || pgErr.Code == "57P01" || pgErr.Code == "57P03"
	}
	return true
}

// prismaError renders the message Prisma emits for a failed invocation.
func prismaError(op string, err error) error {
	if isConnectionError(err) {
		return errText("\nInvalid `prisma." + op + "()` invocation:\n\n\nServer has closed the connection.")
	}
	return err
}

func (a *API) createPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ", err))
		return
	}
	file, header, err := r.FormFile("thumbnailImage")
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ",
			errText("Cannot read properties of undefined (reading 'filename')")))
		return
	}
	defer file.Close()

	if err := os.MkdirAll(a.uploadsDir, 0o755); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ", err))
		return
	}
	filename := fmt.Sprintf("%d-%s", time.Now().UnixMilli(), filepath.Base(header.Filename))
	target := filepath.Join(a.uploadsDir, filename)
	dst, err := os.Create(target)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ", err))
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		dst.Close()
		os.Remove(target)
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ", err))
		return
	}
	if err := dst.Close(); err != nil {
		os.Remove(target)
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ", err))
		return
	}

	form := r.MultipartForm.Value
	field := func(name string) string {
		if v, ok := form[name]; ok && len(v) > 0 {
			return v[0]
		}
		return ""
	}
	userID, _ := jsParseInt(field("userId"))
	newPost := store.NewPost{
		Name:             field("Title"),
		Description:      field("Description"),
		GitHubLink:       optionalString(field("gitHubLink")),
		DeployedLink:     optionalString(field("deployedLink")),
		DemoVideoLink:    optionalString(field("demoVideoLink")),
		TechnologiesUsed: strings.Split(field("technologiesUsed"), ","),
		ThumbnailImgURL:  "/" + filename,
		UserID:           userID,
	}
	postID, err := a.store.CreatePost(ctx, newPost)
	if err != nil {
		os.Remove(target)
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ", err))
		return
	}
	if err := a.store.CreateChatRoom(ctx, postID); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error while uploading post ", err))
		return
	}
	writeJSON(w, http.StatusOK, apiMessage(200, "Post uploaded successfully"))
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (a *API) getPosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	if v := q.Get("userId"); v != "" {
		userID, ok := jsParseInt(v)
		if !ok {
			writeJSON(w, http.StatusOK, apiMessage(500, "Error fetching posts"))
			return
		}
		posts, err := a.store.ListPostsByUser(ctx, userID)
		if err != nil {
			writeJSON(w, http.StatusOK, apiError(500, "Error fetching posts", prismaError("posts.findMany", err)))
			return
		}
		out := make([]postJSON, 0, len(posts))
		for _, p := range posts {
			out = append(out, postToJSON(p))
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": out})
		return
	}

	if v := q.Get("currentUserId"); v != "" {
		userID, ok := jsParseInt(v)
		if !ok {
			writeJSON(w, http.StatusOK, apiMessage(500, "Error fetching posts"))
			return
		}
		posts, statuses, err := a.store.ListPostsWithUserRequest(ctx, userID)
		if err != nil {
			writeJSON(w, http.StatusOK, apiError(500, "Error fetching posts", prismaError("posts.findMany", err)))
			return
		}
		out := make([]postWithRequests, 0, len(posts))
		for _, p := range posts {
			reqs := statuses[p.ID]
			items := make([]contributionStatusJSON, 0, len(reqs))
			for _, s := range reqs {
				items = append(items, contributionStatusJSON{Status: s})
			}
			out = append(out, postWithRequests{postJSON: postToJSON(p), ContributionRequests: items})
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": out})
		return
	}

	posts, err := a.store.ListPosts(ctx)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error fetching posts", prismaError("posts.findMany", err)))
		return
	}
	out := make([]postJSON, 0, len(posts))
	for _, p := range posts {
		out = append(out, postToJSON(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": out})
}

func (a *API) getPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pid, ok := jsParseInt(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "Error getting post",
			errText("NaN is not a valid Int value")))
		return
	}

	// The original returns the whole post list when currentUserId is supplied.
	if v := r.URL.Query().Get("currentUserId"); v != "" {
		userID, ok := jsParseInt(v)
		if !ok {
			writeJSON(w, http.StatusOK, apiError(500, "Error getting post",
				errText("NaN is not a valid Int value")))
			return
		}
		posts, statuses, err := a.store.ListPostsWithUserRequest(ctx, userID)
		if err != nil {
			writeJSON(w, http.StatusOK, apiError(500, "Error getting post", err))
			return
		}
		out := make([]postWithRequests, 0, len(posts))
		for _, p := range posts {
			reqs := statuses[p.ID]
			items := make([]contributionStatusJSON, 0, len(reqs))
			for _, s := range reqs {
				items = append(items, contributionStatusJSON{Status: s})
			}
			out = append(out, postWithRequests{postJSON: postToJSON(p), ContributionRequests: items})
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": out})
		return
	}

	post, err := a.store.GetPostDetail(ctx, pid)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error getting post", err))
		return
	}
	if post == nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error getting post",
			errText("Cannot read properties of null (reading 'user')")))
		return
	}
	accepted, err := a.store.AcceptedContributions(ctx, pid)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error getting post", err))
		return
	}
	detail := postDetailJSON{
		postJSON:             postToJSON(*post),
		ContributionRequests: make([]acceptedContributionJSON, 0, len(accepted)),
		CollegeName:          post.UserCollegeName,
	}
	for _, c := range accepted {
		detail.ContributionRequests = append(detail.ContributionRequests, acceptedContributionJSON{
			contributionJSON: contributionToJSON(c.Contribution),
			Requester: acceptedRequesterJSON{
				Name:        c.RequesterName,
				CollegeName: c.RequesterCollege,
			},
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": detail})
}

func (a *API) deletePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := jsParseInt(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "Error deleting post",
			errText("NaN is not a valid Int value")))
		return
	}
	thumbnail, err := a.store.DeletePost(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, apiError(500, "Error deleting post",
			errText("\nInvalid `prisma.posts.delete()` invocation:\n\n\nAn operation failed because it depends on one or more records that were required but not found. Record to delete does not exist.")))
		return
	}
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error deleting post", err))
		return
	}
	if thumbnail != nil {
		filePath := filepath.Join(a.uploadsDir, *thumbnail)
		if err := os.Remove(filePath); err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, http.StatusOK, apiError(500, "Error deleting post",
					errText(fmt.Sprintf("ENOENT: no such file or directory, unlink '%s'", filePath))))
				return
			}
			writeJSON(w, http.StatusOK, apiError(500, "Error deleting post", err))
			return
		}
	}
	writeJSON(w, http.StatusOK, apiMessage(200, "Post Deleted"))
}

type likeRequest struct {
	UserID any `json:"userID"`
	ID     any `json:"id"`
}

func (a *API) addLike(w http.ResponseWriter, r *http.Request) {
	var body likeRequest
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post", err))
		return
	}
	uid, ok := jsToNumberString(body.UserID)
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post",
			errText("Cannot read properties of undefined (reading 'toString')")))
		return
	}
	postID, ok := jsToInt(body.ID)
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post",
			errText("NaN is not a valid Int value")))
		return
	}

	likes, found, err := a.store.GetPostLikes(r.Context(), postID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post", err))
		return
	}
	if !found {
		writeJSON(w, http.StatusOK, apiMessage(404, "post not found"))
		return
	}
	for _, l := range likes {
		if l == uid {
			writeJSON(w, http.StatusOK, apiMessage("403", "post already liked"))
			return
		}
	}
	updated, err := a.store.SetPostLikes(r.Context(), postID, append(likes, uid))
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": 200, "message": "Post liked", "likesCount": len(updated),
	})
}

func (a *API) removeLike(w http.ResponseWriter, r *http.Request) {
	var body likeRequest
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post", err))
		return
	}
	uid, ok := jsToNumberString(body.UserID)
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post",
			errText("Cannot read properties of undefined (reading 'toString')")))
		return
	}
	postID, ok := jsToInt(body.ID)
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post",
			errText("NaN is not a valid Int value")))
		return
	}

	likes, found, err := a.store.GetPostLikes(r.Context(), postID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post", err))
		return
	}
	if !found {
		// The original answered 404 and then crashed; answering once is the fix.
		writeJSON(w, http.StatusOK, apiMessage(404, "Post not Found"))
		return
	}
	remaining := make([]string, 0, len(likes))
	for _, l := range likes {
		if l != uid {
			remaining = append(remaining, l)
		}
	}
	updated, err := a.store.SetPostLikes(r.Context(), postID, remaining)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "error while liking a post", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": 200, "message": "like removed", "likesCount": len(updated),
	})
}

func (a *API) getFilteredPosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	if keyword := q.Get("keyword"); keyword != "" {
		posts, requests, err := a.store.SearchPostsByKeyword(ctx, keyword, strings.ToUpper(keyword))
		if err != nil {
			writeJSON(w, http.StatusOK, apiError(500, "Internal server error, cannot search", err))
			return
		}
		out := make([]postSearchJSON, 0, len(posts))
		for _, p := range posts {
			reqs := requests[p.ID]
			items := make([]contributionJSON, 0, len(reqs))
			for _, c := range reqs {
				items = append(items, contributionToJSON(c))
			}
			out = append(out, postSearchJSON{postJSON: postToJSON(p), ContributionRequests: items})
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": out})
		return
	}

	if college := q.Get("collegeName"); college != "" {
		posts, err := a.store.ListPostsByCollege(ctx, college)
		if err != nil {
			writeJSON(w, http.StatusOK, apiError(500, "Internal server error, cannot search", err))
			return
		}
		sort.SliceStable(posts, func(i, j int) bool { return posts[i].NumLikes > posts[j].NumLikes })
		if len(posts) > 3 {
			posts = posts[:3]
		}
		out := make([]collegePostJSON, 0, len(posts))
		for _, p := range posts {
			out = append(out, collegePostJSON{
				ID:               p.ID,
				Name:             p.Name,
				Description:      p.Description,
				GitHubLink:       p.GitHubLink,
				DeployedLink:     p.DeployedLink,
				DemoVideoLink:    p.DemoVideoLink,
				ThumbnailImgURL:  p.ThumbnailImgURL,
				TechnologiesUsed: nonNil(p.TechnologiesUsed),
				CreatedAt:        jsTime(p.CreatedAt),
				User:             p.UserName,
				Likes:            nonNil(p.Likes),
				CollegeName:      p.UserCollegeName,
				NumLikes:         p.NumLikes,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": out})
		return
	}

	// No filter: the original never answered. Return an empty result instead.
	writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": []postJSON{}})
}
