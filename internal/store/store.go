// Package store contains the PostgreSQL persistence layer. Queries are explicit
// SQL because the HTTP responses expose the database columns verbatim.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned by update helpers when no row matched.
var ErrNotFound = errors.New("store: row not found")

// Store is a thin wrapper around a pgx pool.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Pool exposes the underlying pool for migrations and health checks.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

// User is a row of the "User" table.
type User struct {
	ID          int
	MobileNo    string
	Name        string
	Email       string
	Password    string
	CollegeName string
	CreatedAt   time.Time
}

// Post is a row of the "Posts" table, optionally joined with the author name.
type Post struct {
	ID               int
	Name             string
	Description      string
	UserID           int
	GitHubLink       *string
	DeployedLink     *string
	Likes            []string
	DemoVideoLink    *string
	ThumbnailImgURL  *string
	TechnologiesUsed []string
	CreatedAt        time.Time
	UserName         string
	UserCollegeName  string
}

// Contribution is a row of the "ContributionRequests" table.
type Contribution struct {
	ID                  int
	RequesterID         int
	PostID              int
	Status              string
	InterestDescription string
	Rating              int
	WishesToWorkOn      string
	CreatedAt           time.Time
	ChatRoomID          *int
}

// ReceivedContribution is a contribution joined with requester and post data.
type ReceivedContribution struct {
	Contribution
	RequesterName    string
	RequesterCollege string
	RequesterEmail   string
	PostName         string
}

// MyContribution is a contribution joined with its post and the post author.
type MyContribution struct {
	Contribution
	PostName        string
	PostDescription string
	PostUserName    string
}

// ChatRoom is a chat room joined with the post summary.
type ChatRoom struct {
	ID            int
	PostID        int
	CreatedAt     time.Time
	PostName      string
	PostThumbnail *string
	Members       []ChatRoomMember
}

// ChatRoomMember is a membership joined with the member's profile.
type ChatRoomMember struct {
	ID          int
	UserID      int
	ChatRoomID  int
	JoinedAt    time.Time
	UserName    string
	UserCollege string
}

// Message is a row of the "Message" table, optionally joined with its sender.
type Message struct {
	ID            int
	ChatRoomID    int
	SenderID      int
	Content       string
	SentAt        time.Time
	SenderName    string
	SenderCollege string
}

func (s *Store) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	const q = `SELECT id, "mobileNo", name, email, password, "collegeName", "created_At"
	           FROM "User" WHERE email = $1`
	return scanUser(s.pool.QueryRow(ctx, q, email))
}

func (s *Store) FindUserByID(ctx context.Context, id int) (*User, error) {
	const q = `SELECT id, "mobileNo", name, email, password, "collegeName", "created_At"
	           FROM "User" WHERE id = $1`
	return scanUser(s.pool.QueryRow(ctx, q, id))
}

func scanUser(row pgx.Row) (*User, error) {
	var u User
	if err := row.Scan(&u.ID, &u.MobileNo, &u.Name, &u.Email, &u.Password, &u.CollegeName, &u.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (s *Store) CreateUser(ctx context.Context, mobileNo, name, email, password, collegeName string) (int, error) {
	const q = `INSERT INTO "User" ("mobileNo", name, email, password, "collegeName")
	           VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id int
	err := s.pool.QueryRow(ctx, q, mobileNo, name, email, password, collegeName).Scan(&id)
	return id, err
}
