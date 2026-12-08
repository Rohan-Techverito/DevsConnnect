package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const postColumns = `p.id, p.name, p.description, p."userId", p."gitHubLink", p."deployedLink",
	p.likes, p."demoVideoLink", p."thumbnailImgURL", p."technologiesUsed", p.created_at,
	u.name, u."collegeName"`

func scanPost(row pgx.Row) (*Post, error) {
	var p Post
	if err := row.Scan(&p.ID, &p.Name, &p.Description, &p.UserID, &p.GitHubLink, &p.DeployedLink,
		&p.Likes, &p.DemoVideoLink, &p.ThumbnailImgURL, &p.TechnologiesUsed, &p.CreatedAt,
		&p.UserName, &p.UserCollegeName); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) ListPosts(ctx context.Context) ([]Post, error) {
	const q = `SELECT ` + postColumns + `
	           FROM "Posts" p JOIN "User" u ON u.id = p."userId"
	           ORDER BY p.created_at ASC`
	rows, err := s.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	posts := []Post{}
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, *p)
	}
	return posts, rows.Err()
}

func (s *Store) ListPostsByUser(ctx context.Context, userID int) ([]Post, error) {
	const q = `SELECT ` + postColumns + `
	           FROM "Posts" p JOIN "User" u ON u.id = p."userId"
	           WHERE p."userId" = $1
	           ORDER BY p.created_at ASC`
	rows, err := s.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	posts := []Post{}
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, *p)
	}
	return posts, rows.Err()
}

// ListPostsWithUserRequest returns every post with the contribution requests
// made by requesterID, keyed by post id.
func (s *Store) ListPostsWithUserRequest(ctx context.Context, requesterID int) ([]Post, map[int][]string, error) {
	posts, err := s.ListPosts(ctx)
	if err != nil {
		return nil, nil, err
	}
	const q = `SELECT "postId", status FROM "ContributionRequests"
	           WHERE "requesterId" = $1 ORDER BY id`
	rows, err := s.pool.Query(ctx, q, requesterID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	byPost := map[int][]string{}
	for rows.Next() {
		var postID int
		var status string
		if err := rows.Scan(&postID, &status); err != nil {
			return nil, nil, err
		}
		byPost[postID] = append(byPost[postID], status)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return posts, byPost, nil
}

// GetPostDetail loads one post with its author and accepted requests.
func (s *Store) GetPostDetail(ctx context.Context, id int) (*Post, error) {
	const q = `SELECT ` + postColumns + `
	           FROM "Posts" p JOIN "User" u ON u.id = p."userId"
	           WHERE p.id = $1`
	p, err := scanPost(s.pool.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) AcceptedContributions(ctx context.Context, postID int) ([]ReceivedContribution, error) {
	const q = `SELECT cr.id, cr."requesterId", cr."postId", cr.status, cr."interestDescription",
	                  cr.rating, cr."wishesToWorkOn", cr.created_at, cr."chatRoomId",
	                  u.name, u."collegeName"
	           FROM "ContributionRequests" cr JOIN "User" u ON u.id = cr."requesterId"
	           WHERE cr."postId" = $1 AND cr.status = 'Accepted'
	           ORDER BY cr.id`
	rows, err := s.pool.Query(ctx, q, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReceivedContribution{}
	for rows.Next() {
		var c ReceivedContribution
		if err := rows.Scan(&c.ID, &c.RequesterID, &c.PostID, &c.Status, &c.InterestDescription,
			&c.Rating, &c.WishesToWorkOn, &c.CreatedAt, &c.ChatRoomID,
			&c.RequesterName, &c.RequesterCollege); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetPostLikes loads the like list used by the like/unlike endpoints.
func (s *Store) GetPostLikes(ctx context.Context, id int) ([]string, bool, error) {
	const q = `SELECT COALESCE(likes, ARRAY[]::text[]) FROM "Posts" WHERE id = $1`
	var likes []string
	if err := s.pool.QueryRow(ctx, q, id).Scan(&likes); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return likes, true, nil
}

func (s *Store) SetPostLikes(ctx context.Context, id int, likes []string) ([]string, error) {
	const q = `UPDATE "Posts" SET likes = $2 WHERE id = $1
	           RETURNING COALESCE(likes, ARRAY[]::text[])`
	var out []string
	if err := s.pool.QueryRow(ctx, q, id, likes).Scan(&out); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return out, nil
}

// NewPost carries the fields accepted by createPost.
type NewPost struct {
	Name             string
	Description      string
	GitHubLink       *string
	DeployedLink     *string
	DemoVideoLink    *string
	TechnologiesUsed []string
	ThumbnailImgURL  string
	UserID           int
}

func (s *Store) CreatePost(ctx context.Context, p NewPost) (int, error) {
	const q = `INSERT INTO "Posts" (name, description, "userId", "gitHubLink", "deployedLink",
	                                likes, "demoVideoLink", "thumbnailImgURL", "technologiesUsed")
	           VALUES ($1, $2, $3, $4, $5, ARRAY[]::text[], $6, $7, $8)
	           RETURNING id`
	var id int
	err := s.pool.QueryRow(ctx, q, p.Name, p.Description, p.UserID, p.GitHubLink, p.DeployedLink,
		p.DemoVideoLink, p.ThumbnailImgURL, p.TechnologiesUsed).Scan(&id)
	return id, err
}

func (s *Store) CreateChatRoom(ctx context.Context, postID int) error {
	const q = `INSERT INTO "ChatRoom" ("postId") VALUES ($1)`
	_, err := s.pool.Exec(ctx, q, postID)
	return err
}

// DeletePost removes a post and returns its stored thumbnail URL.
func (s *Store) DeletePost(ctx context.Context, id int) (*string, error) {
	const q = `DELETE FROM "Posts" WHERE id = $1 RETURNING "thumbnailImgURL"`
	var thumbnail *string
	if err := s.pool.QueryRow(ctx, q, id).Scan(&thumbnail); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return thumbnail, nil
}

// SearchPostsByKeyword mirrors the keyword branch of getFilteredPosts.
func (s *Store) SearchPostsByKeyword(ctx context.Context, keyword, upperKeyword string) ([]Post, map[int][]Contribution, error) {
	const q = `SELECT ` + postColumns + `
	           FROM "Posts" p JOIN "User" u ON u.id = p."userId"
	           WHERE p.name ILIKE '%' || $1 || '%'
	              OR p.description ILIKE '%' || $1 || '%'
	              OR $2 = ANY(COALESCE(p."technologiesUsed", ARRAY[]::text[]))`
	rows, err := s.pool.Query(ctx, q, keyword, upperKeyword)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	posts := []Post{}
	ids := []int{}
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, nil, err
		}
		posts = append(posts, *p)
		ids = append(ids, p.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	requests := map[int][]Contribution{}
	if len(ids) == 0 {
		return posts, requests, nil
	}
	const rq = `SELECT id, "requesterId", "postId", status, "interestDescription", rating,
	                   "wishesToWorkOn", created_at, "chatRoomId"
	            FROM "ContributionRequests" WHERE "postId" = ANY($1) ORDER BY id`
	rrows, err := s.pool.Query(ctx, rq, ids)
	if err != nil {
		return nil, nil, err
	}
	defer rrows.Close()
	for rrows.Next() {
		var c Contribution
		if err := rrows.Scan(&c.ID, &c.RequesterID, &c.PostID, &c.Status, &c.InterestDescription,
			&c.Rating, &c.WishesToWorkOn, &c.CreatedAt, &c.ChatRoomID); err != nil {
			return nil, nil, err
		}
		requests[c.PostID] = append(requests[c.PostID], c)
	}
	return posts, requests, rrows.Err()
}

// CollegePost is the reduced post shape returned by the collegeName filter.
type CollegePost struct {
	Post
	NumLikes int
}

func (s *Store) ListPostsByCollege(ctx context.Context, collegeName string) ([]CollegePost, error) {
	const q = `SELECT p.id, p.name, p.description, p."userId", p."gitHubLink", p."deployedLink",
	                  p.likes, p."demoVideoLink", p."thumbnailImgURL", p."technologiesUsed",
	                  p.created_at, u.name, u."collegeName"
	           FROM "Posts" p JOIN "User" u ON u.id = p."userId"
	           WHERE u."collegeName" = $1`
	rows, err := s.pool.Query(ctx, q, collegeName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CollegePost{}
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.UserID, &p.GitHubLink, &p.DeployedLink,
			&p.Likes, &p.DemoVideoLink, &p.ThumbnailImgURL, &p.TechnologiesUsed, &p.CreatedAt,
			&p.UserName, &p.UserCollegeName); err != nil {
			return nil, err
		}
		out = append(out, CollegePost{Post: p, NumLikes: len(p.Likes)})
	}
	return out, rows.Err()
}
