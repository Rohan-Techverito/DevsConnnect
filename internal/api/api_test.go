package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"devsconnect/internal/api"
	"devsconnect/internal/store"
)

var (
	setupOnce sync.Once
	testPool  *pgxpool.Pool
	setupErr  error
)

// testServer starts the API against an isolated schema in TEST_DATABASE_URL.
func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	setupOnce.Do(func() { setupErr = setupTestDatabase(dsn) })
	if setupErr != nil {
		t.Fatalf("test database setup: %v", setupErr)
	}
	if _, err := testPool.Exec(context.Background(), `TRUNCATE "User", "Posts", "ContributionRequests",
		"ChatRoom", "ChatRoomMember", "Message" RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	uploads := t.TempDir()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(api.New(store.New(testPool), "test-secret", uploads, "", logger).Handler())
	t.Cleanup(srv.Close)
	return srv
}

func setupTestDatabase(dsn string) error {
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, `DROP SCHEMA IF EXISTS devsconnect_test CASCADE`); err != nil {
		return err
	}
	if _, err := admin.Exec(ctx, `CREATE SCHEMA devsconnect_test`); err != nil {
		return err
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return err
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "devsconnect_test"
	testPool, err = pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	return store.Migrate(ctx, testPool)
}

type response struct {
	Status int
	Header http.Header
	Body   map[string]any
	Raw    []byte
}

func request(t *testing.T, srv *httptest.Server, method, path string, body any, headers map[string]string) response {
	t.Helper()
	var reader io.Reader = http.NoBody
	switch b := body.(type) {
	case nil:
	case []byte:
		reader = bytes.NewReader(b)
	case string:
		reader = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, srv.URL+path, reader)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if _, ok := body.(map[string]any); ok && headers["Content-Type"] == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	out := response{Status: resp.StatusCode, Header: resp.Header, Raw: raw}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(raw, &out.Body); err != nil {
			t.Fatalf("%s %s: invalid JSON %q: %v", method, path, raw, err)
		}
	}
	return out
}

func decode(t *testing.T, r response) map[string]any {
	t.Helper()
	if r.Body == nil {
		t.Fatalf("expected a JSON body, got %q", r.Raw)
	}
	return r.Body
}

func num(t *testing.T, v any) int {
	t.Helper()
	f, ok := v.(float64)
	if !ok {
		t.Fatalf("expected a number, got %T (%v)", v, v)
	}
	return int(f)
}

func str(t *testing.T, v any) string {
	t.Helper()
	s, ok := v.(string)
	if !ok {
		t.Fatalf("expected a string, got %T (%v)", v, v)
	}
	return s
}

func register(t *testing.T, srv *httptest.Server, mobile, name, password, email, college string) {
	t.Helper()
	r := request(t, srv, http.MethodPost, "/api/v1/user/register", map[string]any{
		"mobileNo": mobile, "name": name, "password": password, "email": email, "collegeName": college,
	}, nil)
	if got := fmt.Sprint(decode(t, r)["status"]); got != "200" {
		t.Fatalf("register %s: status %v body %s", email, got, r.Raw)
	}
}

func login(t *testing.T, srv *httptest.Server, email, password string) string {
	t.Helper()
	r := request(t, srv, http.MethodGet, "/api/v1/user/login?email="+email+"&password="+password, nil, nil)
	body := decode(t, r)
	if got := num(t, body["status"]); got != 200 {
		t.Fatalf("login %s: status %v body %s", email, got, r.Raw)
	}
	return str(t, body["token"])
}

func createPost(t *testing.T, srv *httptest.Server, userID, technologies string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fields := map[string]string{
		"Title":            "Baseline Post",
		"Description":      "A post about baseline behaviour",
		"gitHubLink":       "https://github.com/example/baseline",
		"deployedLink":     "https://baseline.example.com",
		"demoVideoLink":    "https://video.example.com/baseline",
		"technologiesUsed": technologies,
		"userId":           userID,
	}
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("multipart field: %v", err)
		}
	}
	fw, err := mw.CreateFormFile("thumbnailImage", "thumb.png")
	if err != nil {
		t.Fatalf("multipart file: %v", err)
	}
	if _, err := fw.Write([]byte("PNGDATA")); err != nil {
		t.Fatalf("multipart write: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("multipart close: %v", err)
	}
	r := request(t, srv, http.MethodPost, "/api/v1/posts/createPost", buf.Bytes(),
		map[string]string{"Content-Type": mw.FormDataContentType()})
	body := decode(t, r)
	if got := num(t, body["status"]); got != 200 {
		t.Fatalf("createPost: body %s", r.Raw)
	}
}

func TestRegisterAndLogin(t *testing.T) {
	srv := testServer(t)

	register(t, srv, "9000000001", "Alice", "password1", "alice@example.com", "iit delhi")

	dup := decode(t, request(t, srv, http.MethodPost, "/api/v1/user/register", map[string]any{
		"mobileNo": "9000000001", "name": "Alice", "password": "password1",
		"email": "alice@example.com", "collegeName": "iit delhi",
	}, nil))
	if got := str(t, dup["status"]); got != "400" {
		t.Fatalf("duplicate status = %v", got)
	}
	if got := str(t, dup["message"]); got != "User already registered with this email or registration no " {
		t.Fatalf("duplicate message = %q", got)
	}

	short := decode(t, request(t, srv, http.MethodPost, "/api/v1/user/register", map[string]any{
		"mobileNo": "9000000003", "name": "Eve", "password": "123",
		"email": "eve@example.com", "collegeName": "iiit",
	}, nil))
	if got := num(t, short["status"]); got != 400 {
		t.Fatalf("short password status = %v", got)
	}

	wrong := decode(t, request(t, srv, http.MethodGet,
		"/api/v1/user/login?email=alice@example.com&password=nope", nil, nil))
	if got := num(t, wrong["status"]); got != 400 || str(t, wrong["message"]) != "Invalid credentials" {
		t.Fatalf("wrong password: %s", wrong)
	}

	missing := decode(t, request(t, srv, http.MethodGet, "/api/v1/user/login?email=alice@example.com", nil, nil))
	if got := str(t, missing["error"]); got != "data and hash arguments required" {
		t.Fatalf("missing password error = %q", got)
	}

	unknown := decode(t, request(t, srv, http.MethodGet,
		"/api/v1/user/login?email=nobody@example.com&password=x", nil, nil))
	if got := str(t, unknown["message"]); got != "user not found, please register to login" {
		t.Fatalf("unknown user message = %q", got)
	}

	body := decode(t, request(t, srv, http.MethodGet,
		"/api/v1/user/login?email=alice@example.com&password=password1", nil, nil))
	if got := num(t, body["status"]); got != 200 {
		t.Fatalf("login status = %v", got)
	}
	userData, ok := body["userData"].(map[string]any)
	if !ok {
		t.Fatalf("userData missing: %s", body)
	}
	if got := str(t, userData["collegeName"]); got != "IIT DELHI" {
		t.Fatalf("collegeName = %q", got)
	}
	token := str(t, body["token"])

	auth := request(t, srv, http.MethodGet, "/api/v1/user/userAuth", nil, map[string]string{"Authorization": token})
	if auth.Status != http.StatusOK || decode(t, auth)["ok"] != true {
		t.Fatalf("userAuth valid: %d %s", auth.Status, auth.Raw)
	}
	bad := request(t, srv, http.MethodGet, "/api/v1/user/userAuth", nil, map[string]string{"Authorization": "garbage"})
	if bad.Status != http.StatusUnauthorized {
		t.Fatalf("userAuth invalid status = %d", bad.Status)
	}
}

func TestPostsLifecycle(t *testing.T) {
	srv := testServer(t)
	register(t, srv, "9000000001", "Alice", "password1", "alice@example.com", "iit delhi")
	register(t, srv, "9000000002", "Bob", "password2", "bob@example.com", "nit trichy")
	login(t, srv, "alice@example.com", "password1")
	bobToken := login(t, srv, "bob@example.com", "password2")
	if bobToken == "" {
		t.Fatal("empty token")
	}

	createPost(t, srv, "1", "REACT,NODE")

	list := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getPosts", nil, nil))
	data := list["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("posts = %s", list)
	}
	post := data[0].(map[string]any)
	if got := str(t, post["user"]); got != "Alice" {
		t.Fatalf("post user = %q", got)
	}
	if got := post["likes"].([]any); len(got) != 0 {
		t.Fatalf("likes = %v", got)
	}
	if got := post["technologiesUsed"].([]any); len(got) != 2 || str(t, got[0]) != "REACT" {
		t.Fatalf("technologiesUsed = %v", got)
	}
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`).MatchString(str(t, post["created_at"])) {
		t.Fatalf("created_at = %q", post["created_at"])
	}

	detail := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getPost/1", nil, nil))
	detailData := detail["data"].(map[string]any)
	if got := str(t, detailData["collegeName"]); got != "IIT DELHI" {
		t.Fatalf("detail collegeName = %q", got)
	}
	if got := detailData["contributionRequests"].([]any); len(got) != 0 {
		t.Fatalf("contributionRequests = %v", got)
	}

	missing := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getPost/999", nil, nil))
	if got := str(t, missing["error"]); got != "Cannot read properties of null (reading 'user')" {
		t.Fatalf("missing post error = %q", got)
	}

	like := decode(t, request(t, srv, http.MethodPut, "/api/v1/posts/addLike",
		map[string]any{"userID": 2, "id": 1}, nil))
	if got := num(t, like["likesCount"]); got != 1 {
		t.Fatalf("likesCount = %v", got)
	}
	dup := decode(t, request(t, srv, http.MethodPut, "/api/v1/posts/addLike",
		map[string]any{"userID": 2, "id": 1}, nil))
	if got := str(t, dup["status"]); got != "403" {
		t.Fatalf("duplicate like status = %v", got)
	}
	removed := decode(t, request(t, srv, http.MethodPut, "/api/v1/posts/removeLike",
		map[string]any{"userID": 2, "id": 1}, nil))
	if got := num(t, removed["likesCount"]); got != 0 {
		t.Fatalf("likesCount after removal = %v", got)
	}
	missingPost := decode(t, request(t, srv, http.MethodPut, "/api/v1/posts/removeLike",
		map[string]any{"userID": 2, "id": 999}, nil))
	if got := num(t, missingPost["status"]); got != 404 {
		t.Fatalf("removeLike missing post status = %v", got)
	}

	keyword := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getFilteredPosts?keyword=baseline", nil, nil))
	if got := len(keyword["data"].([]any)); got != 1 {
		t.Fatalf("keyword results = %d", got)
	}
	tech := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getFilteredPosts?keyword=REACT", nil, nil))
	if got := len(tech["data"].([]any)); got != 1 {
		t.Fatalf("technology results = %d", got)
	}
	college := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getFilteredPosts?collegeName=IIT%20DELHI", nil, nil))
	collegeData := college["data"].([]any)
	if len(collegeData) != 1 || num(t, collegeData[0].(map[string]any)["numLikes"]) != 0 {
		t.Fatalf("college results = %s", college)
	}
	empty := request(t, srv, http.MethodGet, "/api/v1/posts/getFilteredPosts", nil, nil)
	if empty.Status != http.StatusOK || len(decode(t, empty)["data"].([]any)) != 0 {
		t.Fatalf("unfiltered request = %d %s", empty.Status, empty.Raw)
	}

	deleted := decode(t, request(t, srv, http.MethodDelete, "/api/v1/posts/deletePost/1", nil, nil))
	if got := str(t, deleted["message"]); got != "Post Deleted" {
		t.Fatalf("delete message = %q", got)
	}
	after := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getPosts", nil, nil))
	if got := len(after["data"].([]any)); got != 0 {
		t.Fatalf("posts after delete = %d", got)
	}
}

func TestContributionAndChat(t *testing.T) {
	srv := testServer(t)
	register(t, srv, "9000000001", "Alice", "password1", "alice@example.com", "iit delhi")
	register(t, srv, "9000000002", "Bob", "password2", "bob@example.com", "nit trichy")
	login(t, srv, "alice@example.com", "password1")
	login(t, srv, "bob@example.com", "password2")
	createPost(t, srv, "1", "REACT,NODE")

	created := decode(t, request(t, srv, http.MethodPost,
		"/api/v1/posts/ContributionRequests/createRequest", map[string]any{
			"requesterId": 2, "postId": 1, "status": "Pending",
			"interestDescription": "I can help with the UI", "wishesToWorkOn": "Frontend",
		}, nil))
	reqData := created["data"].(map[string]any)
	if got := num(t, reqData["id"]); got != 1 {
		t.Fatalf("request id = %v", got)
	}
	if reqData["chatRoomId"] != nil {
		t.Fatalf("chatRoomId = %v", reqData["chatRoomId"])
	}

	mine := decode(t, request(t, srv, http.MethodGet,
		"/api/v1/posts/ContributionRequests/getMyRequests?userId=2", nil, nil))
	if got := num(t, mine["status"]); got != 500 {
		t.Fatalf("getMyRequests status = %v", got)
	}
	mineData := mine["data"].([]any)
	if len(mineData) != 1 || str(t, mineData[0].(map[string]any)["status"]) != "Pending" {
		t.Fatalf("getMyRequests data = %v", mineData)
	}

	received := decode(t, request(t, srv, http.MethodGet,
		"/api/v1/posts/ContributionRequests/getRequests?userId=1", nil, nil))
	receivedData := received["data"].([]any)
	if len(receivedData) != 1 {
		t.Fatalf("getRequests = %v", received)
	}
	first := receivedData[0].(map[string]any)
	if got := first["requesterName"]; got != "Bob" {
		t.Fatalf("requesterName = %v", got)
	}
	if got := first["postName"]; got != "Baseline Post" {
		t.Fatalf("postName = %v", got)
	}

	notFound := request(t, srv, http.MethodGet,
		"/api/v1/posts/ContributionRequests/getRequests?userId=999", nil, nil)
	if notFound.Status != http.StatusNotFound || str(t, decode(t, notFound)["message"]) != "User not found" {
		t.Fatalf("missing user = %d %s", notFound.Status, notFound.Raw)
	}

	missingReq := decode(t, request(t, srv, http.MethodPut,
		"/api/v1/posts/ContributionRequests/updateStatus", map[string]any{
			"id": 999, "requesterId": 2, "postId": 1, "status": "Accepted",
		}, nil))
	if got := num(t, missingReq["status"]); got != 401 {
		t.Fatalf("missing request status = %v", got)
	}

	accepted := decode(t, request(t, srv, http.MethodPut,
		"/api/v1/posts/ContributionRequests/updateStatus", map[string]any{
			"id": 1, "requesterId": 2, "postId": 1, "status": "Accepted",
		}, nil))
	if got := num(t, accepted["chatRoomUserStatus"]); got != 200 {
		t.Fatalf("chatRoomUserStatus = %v", got)
	}

	rating := decode(t, request(t, srv, http.MethodPut,
		"/api/v1/posts/ContributionRequests/updateRating", map[string]any{
			"reqId": 1, "value": 5,
		}, nil))
	if got := num(t, rating["status"]); got != 200 {
		t.Fatalf("rating status = %v", got)
	}

	rooms := decode(t, request(t, srv, http.MethodGet, "/api/v1/2/discuss/getChatRooms?userId=2", nil, nil))
	roomsData := rooms["data"].([]any)
	if len(roomsData) != 1 {
		t.Fatalf("chat rooms = %v", rooms)
	}
	room := roomsData[0].(map[string]any)
	members := room["members"].([]any)
	if len(members) != 1 || num(t, members[0].(map[string]any)["userId"]) != 2 {
		t.Fatalf("members = %v", members)
	}

	sent := decode(t, request(t, srv, http.MethodPost, "/api/v1/2/discuss/sendMessage", map[string]any{
		"chatRoomId": 1, "senderId": 2, "content": "Hello team",
	}, nil))
	if got := str(t, sent["message"]); got != "Sucess" {
		t.Fatalf("sendMessage message = %q", got)
	}
	messages := decode(t, request(t, srv, http.MethodGet, "/api/v1/2/discuss/getMessages/1", nil, nil))
	msgs := messages["messages"].([]any)
	if len(msgs) != 1 {
		t.Fatalf("messages = %v", messages)
	}
	if got := msgs[0].(map[string]any)["sender"].(map[string]any)["name"]; got != "Bob" {
		t.Fatalf("sender = %v", got)
	}

	detail := decode(t, request(t, srv, http.MethodGet, "/api/v1/posts/getPost/1", nil, nil))
	detailData := detail["data"].(map[string]any)
	requests := detailData["contributionRequests"].([]any)
	if len(requests) != 1 {
		t.Fatalf("accepted requests = %v", requests)
	}
	acceptedReq := requests[0].(map[string]any)
	if got := num(t, acceptedReq["rating"]); got != 5 {
		t.Fatalf("rating = %v", got)
	}
	if got := acceptedReq["requester"].(map[string]any)["collegeName"]; got != "NIT TRICHY" {
		t.Fatalf("requester college = %v", got)
	}
}
