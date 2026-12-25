package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const GameTicketTTL = 60 * time.Second

var ErrInvalidGameTicket = errors.New("invalid game ticket")

// PublicProfile is the display identity games may read. No email or secrets.
type PublicProfile struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

func (s *Service) PublicProfileByID(ctx context.Context, id string) (*PublicProfile, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, pgx.ErrNoRows
	}
	var p PublicProfile
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, username, avatar_url FROM users WHERE id = $1::uuid
	`, id).Scan(&p.ID, &p.Username, &p.AvatarURL)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// IssueGameTicket creates a one-time authorization code for the game site.
func (s *Service) IssueGameTicket(ctx context.Context, userID string) (plain string, err error) {
	plain, hash, err := NewVerifyToken()
	if err != nil {
		return "", err
	}
	expires := time.Now().Add(GameTicketTTL)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO game_login_tickets (id, token_hash, user_id, expires_at)
		VALUES ($1, $2, $3::uuid, $4)
	`, uuid.NewString(), hash, userID, expires)
	if err != nil {
		return "", err
	}
	return plain, nil
}

// ConsumeGameTicket returns the public profile grant for a one-time code.
func (s *Service) ConsumeGameTicket(ctx context.Context, ticket string) (*PublicProfile, error) {
	ticket = strings.TrimSpace(ticket)
	if ticket == "" {
		return nil, ErrInvalidGameTicket
	}
	hash := HashToken(ticket)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID string
	var expires time.Time
	var usedAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT user_id::text, expires_at, used_at
		FROM game_login_tickets WHERE token_hash = $1 FOR UPDATE
	`, hash).Scan(&userID, &expires, &usedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidGameTicket
	}
	if err != nil {
		return nil, err
	}
	if usedAt != nil || time.Now().After(expires) {
		return nil, ErrInvalidGameTicket
	}
	if _, err := tx.Exec(ctx, `UPDATE game_login_tickets SET used_at = now() WHERE token_hash = $1`, hash); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.PublicProfileByID(ctx, userID)
}
