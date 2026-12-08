package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type NewContribution struct {
	RequesterID         int
	PostID              int
	Status              string
	InterestDescription string
	WishesToWorkOn      string
}

func (s *Store) CreateContribution(ctx context.Context, c NewContribution) (*Contribution, error) {
	const q = `INSERT INTO "ContributionRequests"
	               ("requesterId", "postId", status, "interestDescription", "wishesToWorkOn")
	           VALUES ($1, $2, $3, $4, $5)
	           RETURNING id, "requesterId", "postId", status, "interestDescription", rating,
	                     "wishesToWorkOn", created_at, "chatRoomId"`
	out := &Contribution{}
	err := s.pool.QueryRow(ctx, q, c.RequesterID, c.PostID, c.Status, c.InterestDescription, c.WishesToWorkOn).
		Scan(&out.ID, &out.RequesterID, &out.PostID, &out.Status, &out.InterestDescription,
			&out.Rating, &out.WishesToWorkOn, &out.CreatedAt, &out.ChatRoomID)
	return out, err
}

func (s *Store) FindContribution(ctx context.Context, id, requesterID, postID int) (*Contribution, error) {
	const q = `SELECT id, "requesterId", "postId", status, "interestDescription", rating,
	                  "wishesToWorkOn", created_at, "chatRoomId"
	           FROM "ContributionRequests"
	           WHERE id = $1 AND "requesterId" = $2 AND "postId" = $3`
	out := &Contribution{}
	err := s.pool.QueryRow(ctx, q, id, requesterID, postID).
		Scan(&out.ID, &out.RequesterID, &out.PostID, &out.Status, &out.InterestDescription,
			&out.Rating, &out.WishesToWorkOn, &out.CreatedAt, &out.ChatRoomID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateContributionStatus(ctx context.Context, id, requesterID, postID int, status string) (*Contribution, error) {
	const q = `UPDATE "ContributionRequests" SET status = $4
	           WHERE id = $1 AND "requesterId" = $2 AND "postId" = $3
	           RETURNING id, "requesterId", "postId", status, "interestDescription", rating,
	                     "wishesToWorkOn", created_at, "chatRoomId"`
	out := &Contribution{}
	err := s.pool.QueryRow(ctx, q, id, requesterID, postID, status).
		Scan(&out.ID, &out.RequesterID, &out.PostID, &out.Status, &out.InterestDescription,
			&out.Rating, &out.WishesToWorkOn, &out.CreatedAt, &out.ChatRoomID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) FindChatRoomByPostID(ctx context.Context, postID int) (int, error) {
	const q = `SELECT id FROM "ChatRoom" WHERE "postId" = $1`
	var id int
	if err := s.pool.QueryRow(ctx, q, postID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	return id, nil
}

func (s *Store) CreateChatRoomMember(ctx context.Context, userID, chatRoomID int) error {
	const q = `INSERT INTO "ChatRoomMember" ("userId", "chatRoomId") VALUES ($1, $2)`
	_, err := s.pool.Exec(ctx, q, userID, chatRoomID)
	return err
}

// ListReceivedContributions returns every contribution request on the posts a
// user owns, in post creation order.
func (s *Store) ListReceivedContributions(ctx context.Context, userID int) ([]ReceivedContribution, error) {
	const q = `SELECT cr.id, cr."requesterId", cr."postId", cr.status, cr."interestDescription",
	                  cr.rating, cr."wishesToWorkOn", cr.created_at, cr."chatRoomId",
	                  u.name, u."collegeName", u.email, p.name
	           FROM "Posts" p
	           JOIN "ContributionRequests" cr ON cr."postId" = p.id
	           JOIN "User" u ON u.id = cr."requesterId"
	           WHERE p."userId" = $1
	           ORDER BY p.created_at ASC, cr.id ASC`
	rows, err := s.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReceivedContribution{}
	for rows.Next() {
		var c ReceivedContribution
		if err := rows.Scan(&c.ID, &c.RequesterID, &c.PostID, &c.Status, &c.InterestDescription,
			&c.Rating, &c.WishesToWorkOn, &c.CreatedAt, &c.ChatRoomID,
			&c.RequesterName, &c.RequesterCollege, &c.RequesterEmail, &c.PostName); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListMyContributions returns the contribution requests made by a user.
func (s *Store) ListMyContributions(ctx context.Context, userID int) ([]MyContribution, error) {
	const q = `SELECT cr.id, cr."requesterId", cr."postId", cr.status, cr."interestDescription",
	                  cr.rating, cr."wishesToWorkOn", cr.created_at, cr."chatRoomId",
	                  p.name, p.description, u.name
	           FROM "ContributionRequests" cr
	           JOIN "Posts" p ON p.id = cr."postId"
	           JOIN "User" u ON u.id = p."userId"
	           WHERE cr."requesterId" = $1
	           ORDER BY cr.created_at DESC`
	rows, err := s.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MyContribution{}
	for rows.Next() {
		var c MyContribution
		if err := rows.Scan(&c.ID, &c.RequesterID, &c.PostID, &c.Status, &c.InterestDescription,
			&c.Rating, &c.WishesToWorkOn, &c.CreatedAt, &c.ChatRoomID,
			&c.PostName, &c.PostDescription, &c.PostUserName); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) UpdateContributionRating(ctx context.Context, id, value int) error {
	const q = `UPDATE "ContributionRequests" SET rating = $2 WHERE id = $1`
	tag, err := s.pool.Exec(ctx, q, id, value)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
