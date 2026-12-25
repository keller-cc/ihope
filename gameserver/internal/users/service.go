package users

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/keller-cc/ihope/gameserver/internal/identity"
)

const ProviderIHope = "ihope"

var ErrNotFound = errors.New("user not found")

type User struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Get(ctx context.Context, id string) (*User, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrNotFound
	}
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, username, avatar_url FROM users WHERE id = $1::uuid
	`, id).Scan(&u.ID, &u.Username, &u.AvatarURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Service) Username(ctx context.Context, userID string) (string, error) {
	u, err := s.Get(ctx, userID)
	if err != nil {
		return "", err
	}
	return u.Username, nil
}

func ValidateUsername(username string) bool {
	username = strings.TrimSpace(username)
	n := 0
	for range username {
		n++
	}
	return n >= 1 && n <= 24
}

func (s *Service) SetUsername(ctx context.Context, userID, username string) (*User, error) {
	username = strings.TrimSpace(username)
	if !ValidateUsername(username) {
		return nil, errors.New("昵称需为 1–24 个字符")
	}
	var taken bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM users WHERE username = $1 AND id <> $2::uuid)
	`, username, userID).Scan(&taken); err != nil {
		return nil, err
	}
	if taken {
		return nil, errors.New("昵称已被占用")
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET username = $2, updated_at = now() WHERE id = $1::uuid
	`, userID, username)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.Get(ctx, userID)
}

func (s *Service) SetAvatarURL(ctx context.Context, userID, avatarURL string) (*User, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET avatar_url = $2, updated_at = now() WHERE id = $1::uuid
	`, userID, avatarURL)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.Get(ctx, userID)
}

func (s *Service) Lookup(ctx context.Context, ids []string) (map[string]identity.Profile, error) {
	out := map[string]identity.Profile{}
	clean := uniqueIDs(ids)
	if len(clean) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, username, avatar_url FROM users WHERE id::text = ANY($1)
	`, clean)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p identity.Profile
		if err := rows.Scan(&p.ID, &p.Username, &p.AvatarURL); err != nil {
			return nil, err
		}
		out[p.ID] = p
	}
	return out, rows.Err()
}

// LoginWithIHope upserts a local game user from an IHope profile grant.
func (s *Service) LoginWithIHope(ctx context.Context, grant identity.Profile) (*User, error) {
	providerID := strings.TrimSpace(grant.ID)
	if providerID == "" {
		return nil, errors.New("missing provider user")
	}
	username := strings.TrimSpace(grant.Username)
	if username == "" {
		username = "player"
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		SELECT user_id::text FROM user_identities
		WHERE provider = $1 AND provider_user_id = $2
	`, ProviderIHope, providerID).Scan(&userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		userID = uuid.NewString()
		username = uniqueUsername(ctx, tx, username)
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, username, avatar_url) VALUES ($1::uuid, $2, $3)
		`, userID, username, grant.AvatarURL); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_identities (user_id, provider, provider_user_id)
			VALUES ($1::uuid, $2, $3)
		`, userID, ProviderIHope, providerID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.Get(ctx, userID)
}

func uniqueUsername(ctx context.Context, tx pgx.Tx, base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "player"
	}
	candidate := base
	for i := 0; i < 50; i++ {
		var taken bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`, candidate).Scan(&taken)
		if !taken {
			return candidate
		}
		suffix := uuid.NewString()[:4]
		candidate = base + suffix
		if len([]rune(candidate)) > 24 {
			runes := []rune(base)
			if len(runes) > 20 {
				runes = runes[:20]
			}
			candidate = string(runes) + suffix
		}
	}
	return uuid.NewString()[:8]
}

func uniqueIDs(ids []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
		if len(out) >= 50 {
			break
		}
	}
	return out
}
