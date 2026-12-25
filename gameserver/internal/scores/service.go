package scores

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/keller-cc/ihope/gameserver/internal/identity"
)

type ScoreRow struct {
	Rank      int     `json:"rank"`
	UserID    string  `json:"userId"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
	Score     int     `json:"score"`
	CreatedAt string  `json:"createdAt"`
}

type Directory interface {
	Lookup(ctx context.Context, ids []string) (map[string]identity.Profile, error)
}

type Service struct {
	pool *pgxpool.Pool
	dir  Directory
}

func NewService(pool *pgxpool.Pool, dir Directory) *Service {
	return &Service{pool: pool, dir: dir}
}

const dinoGameID = "dino"

func (s *Service) SubmitDinoScore(ctx context.Context, userID, username string, score int) (best int, improved bool, err error) {
	if score < 0 {
		return 0, false, errors.New("invalid score")
	}
	if score > 1_000_000 {
		return 0, false, errors.New("score too high")
	}
	var prev int
	err = s.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(score), 0) FROM game_scores
		WHERE game_id = $1 AND user_id = $2
	`, dinoGameID, userID).Scan(&prev)
	if err != nil {
		return 0, false, err
	}
	if score <= prev {
		return prev, false, nil
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO game_scores (game_id, user_id, username, score)
		VALUES ($1, $2, $3, $4)
	`, dinoGameID, userID, username, score)
	if err != nil {
		return prev, false, err
	}
	return score, true, nil
}

func (s *Service) ListDinoLeaderboard(ctx context.Context, limit int) ([]ScoreRow, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.listDinoLeaderboard(ctx, limit)
}

func (s *Service) AdminListDinoLeaderboard(ctx context.Context, limit int) ([]ScoreRow, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	return s.listDinoLeaderboard(ctx, limit)
}

func (s *Service) listDinoLeaderboard(ctx context.Context, limit int) ([]ScoreRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.user_id::text, b.username, b.score, b.created_at::text
		FROM (
			SELECT DISTINCT ON (user_id) user_id, username, score, created_at
			FROM game_scores
			WHERE game_id = $1
			ORDER BY user_id, score DESC, created_at ASC
		) b
		ORDER BY b.score DESC, b.created_at ASC
		LIMIT $2
	`, dinoGameID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ScoreRow, 0, limit)
	ids := make([]string, 0, limit)
	rank := 0
	for rows.Next() {
		rank++
		var r ScoreRow
		if err := rows.Scan(&r.UserID, &r.Username, &r.Score, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Rank = rank
		r.Username = strings.TrimSpace(r.Username)
		out = append(out, r)
		ids = append(ids, r.UserID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	s.overlayProfiles(ctx, out, ids)
	return out, nil
}

func (s *Service) overlayProfiles(ctx context.Context, rows []ScoreRow, ids []string) {
	if s.dir == nil || len(ids) == 0 {
		return
	}
	profiles, err := s.dir.Lookup(ctx, ids)
	if err != nil {
		return
	}
	for i := range rows {
		if p, ok := profiles[rows[i].UserID]; ok {
			if strings.TrimSpace(p.Username) != "" {
				rows[i].Username = p.Username
			}
			rows[i].AvatarURL = p.AvatarURL
		}
	}
}

func (s *Service) AdminDeleteDinoScores(ctx context.Context, userID string) (int64, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return 0, errors.New("user id required")
	}
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM game_scores WHERE game_id = $1 AND user_id = $2::uuid
	`, dinoGameID, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Service) AdminSetDinoScore(ctx context.Context, userID, username string, score int) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return errors.New("user id required")
	}
	if score < 0 {
		return errors.New("invalid score")
	}
	if score > 1_000_000 {
		return errors.New("score too high")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		DELETE FROM game_scores WHERE game_id = $1 AND user_id = $2::uuid
	`, dinoGameID, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO game_scores (game_id, user_id, username, score)
		VALUES ($1, $2::uuid, $3, $4)
	`, dinoGameID, userID, username, score); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) MyDinoBest(ctx context.Context, userID string) (int, error) {
	var best int
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(score), 0) FROM game_scores
		WHERE game_id = $1 AND user_id = $2
	`, dinoGameID, userID).Scan(&best)
	return best, err
}
