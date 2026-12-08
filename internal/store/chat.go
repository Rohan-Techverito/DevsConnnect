package store

import (
	"context"
)

// ChatRoomsForUser lists the rooms a user belongs to, with the post summary and
// the user's own membership.
func (s *Store) ChatRoomsForUser(ctx context.Context, userID int) ([]ChatRoom, error) {
	const q = `SELECT cr.id, cr."postId", cr.created_at, p.name, p."thumbnailImgURL"
	           FROM "ChatRoom" cr JOIN "Posts" p ON p.id = cr."postId"
	           WHERE EXISTS (
	               SELECT 1 FROM "ChatRoomMember" m
	               WHERE m."chatRoomId" = cr.id AND m."userId" = $1
	           )`
	rows, err := s.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rooms := []ChatRoom{}
	ids := []int{}
	for rows.Next() {
		var r ChatRoom
		if err := rows.Scan(&r.ID, &r.PostID, &r.CreatedAt, &r.PostName, &r.PostThumbnail); err != nil {
			return nil, err
		}
		rooms = append(rooms, r)
		ids = append(ids, r.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return rooms, nil
	}
	const mq = `SELECT m.id, m."userId", m."chatRoomId", m.joined_at, u.name, u."collegeName"
	            FROM "ChatRoomMember" m JOIN "User" u ON u.id = m."userId"
	            WHERE m."chatRoomId" = ANY($1) AND m."userId" = $2
	            ORDER BY m.id`
	mrows, err := s.pool.Query(ctx, mq, ids, userID)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	byRoom := map[int][]ChatRoomMember{}
	for mrows.Next() {
		var m ChatRoomMember
		if err := mrows.Scan(&m.ID, &m.UserID, &m.ChatRoomID, &m.JoinedAt, &m.UserName, &m.UserCollege); err != nil {
			return nil, err
		}
		byRoom[m.ChatRoomID] = append(byRoom[m.ChatRoomID], m)
	}
	if err := mrows.Err(); err != nil {
		return nil, err
	}
	for i := range rooms {
		rooms[i].Members = byRoom[rooms[i].ID]
		if rooms[i].Members == nil {
			rooms[i].Members = []ChatRoomMember{}
		}
	}
	return rooms, nil
}

func (s *Store) CreateMessage(ctx context.Context, chatRoomID, senderID int, content string) (*Message, error) {
	const q = `INSERT INTO "Message" ("chatRoomId", "senderId", content)
	           VALUES ($1, $2, $3)
	           RETURNING id, "chatRoomId", "senderId", content, sent_at`
	m := &Message{}
	err := s.pool.QueryRow(ctx, q, chatRoomID, senderID, content).
		Scan(&m.ID, &m.ChatRoomID, &m.SenderID, &m.Content, &m.SentAt)
	return m, err
}

func (s *Store) MessagesForRoom(ctx context.Context, chatRoomID int) ([]Message, error) {
	const q = `SELECT m.id, m."chatRoomId", m."senderId", m.content, m.sent_at,
	                  u.name, u."collegeName"
	           FROM "Message" m JOIN "User" u ON u.id = m."senderId"
	           WHERE m."chatRoomId" = $1
	           ORDER BY m.id`
	rows, err := s.pool.Query(ctx, q, chatRoomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ChatRoomID, &m.SenderID, &m.Content, &m.SentAt,
			&m.SenderName, &m.SenderCollege); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
