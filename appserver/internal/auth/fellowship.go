package auth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

func ParseFellowshipCodes(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var parts []string
	if strings.HasPrefix(raw, "[") {
		if err := json.Unmarshal([]byte(raw), &parts); err != nil {
			return nil
		}
	} else {
		parts = strings.Split(raw, ",")
	}
	return uniqueFellowshipCodes(parts)
}

func uniqueFellowshipCodes(parts []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		code := strings.TrimSpace(part)
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (s *Service) EnsureFellowshipsBootstrapped(ctx context.Context) error {
	codes := s.opt.FellowshipCodes

	var domainID string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text FROM autonomous_domains ORDER BY created_at ASC LIMIT 1
	`).Scan(&domainID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.pool.QueryRow(ctx, `
			INSERT INTO autonomous_domains (name) VALUES ('默认自治域')
			RETURNING id::text
		`).Scan(&domainID)
	}
	if err != nil {
		return err
	}

	var defaultID string
	for i, code := range codes {
		name := code
		if i == 0 {
			name = "默认团契"
		}
		var fellowshipID string
		err = s.pool.QueryRow(ctx, `
			INSERT INTO fellowships (code, name, domain_id)
			VALUES ($1, $2, $3::uuid)
			ON CONFLICT (code) DO UPDATE SET code = fellowships.code
			RETURNING id::text
		`, code, name, domainID).Scan(&fellowshipID)
		if err != nil {
			return err
		}
		if i == 0 {
			defaultID = fellowshipID
		}
	}

	if defaultID == "" {
		err = s.pool.QueryRow(ctx, `
			SELECT id::text FROM fellowships ORDER BY created_at ASC LIMIT 1
		`).Scan(&defaultID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("FELLOWSHIP_CODE is required")
		}
		if err != nil {
			return err
		}
	}

	_, err = s.pool.Exec(ctx, `
		UPDATE users SET fellowship_id = $1::uuid WHERE fellowship_id IS NULL
	`, defaultID)
	return err
}

func (s *Service) lookupFellowshipID(ctx context.Context, code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", ErrInvalidFellowshipCode
	}
	var id string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text FROM fellowships WHERE code = $1
	`, code).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidFellowshipCode
	}
	if err != nil {
		return "", err
	}
	return id, nil
}
